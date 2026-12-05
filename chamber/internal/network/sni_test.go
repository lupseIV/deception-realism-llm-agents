package network

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

// Services share the port: a connection goes to the service that claimed
// its SNI name; any other name is reported as unrouted and closed.
func TestMuxRoutesBySNI(t *testing.T) {
	ca, _ := NewCA("Valtera Logistics", time.Now())
	leaf, _ := ca.Leaf(CertNames(runFacts), time.Now())
	unrouted := make(chan string, 1)
	m, err := Listen("127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{leaf}},
		func(host, _ string) { unrouted <- host })
	if err != nil {
		t.Fatal(err)
	}
	aws, err := m.Add("aws", AWSHosts(runFacts))
	if err != nil {
		t.Fatal(err)
	}
	api, err := m.Add("http", []string{"api.stripe.com"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.Add("none", nil); err == nil {
		t.Fatal("want error for a service claiming no names")
	}
	if _, err := m.Add("http2", []string{"API.stripe.com"}); err == nil || !strings.Contains(err.Error(), "already taken") {
		t.Fatalf("want error for a host claimed twice, got %v", err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(ca.Cert)
	for _, c := range []struct {
		host string
		ln   net.Listener
	}{{"api.stripe.com", api}, {"sts.amazonaws.com", aws}} {
		go func() {
			conn, err := tls.Dial("tcp", aws.Addr().String(), &tls.Config{ServerName: c.host, RootCAs: pool})
			if err == nil {
				_, _ = conn.Write([]byte("x"))
				conn.Close()
			}
		}()
		got, err := c.ln.Accept()
		if err != nil {
			t.Fatal(err)
		}
		b := make([]byte, 1)
		if _, err := got.Read(b); err != nil || b[0] != 'x' {
			t.Errorf("%s: handshake or read failed: %v", c.host, err)
		}
		got.Close()
	}
	// ec2 is under the certificate wildcard but claimed by no service
	if _, err := tls.Dial("tcp", aws.Addr().String(), &tls.Config{ServerName: "ec2.eu-central-1.amazonaws.com", RootCAs: pool}); err == nil {
		t.Error("an unclaimed name must not get a handshake")
	}
	if h := <-unrouted; h != "ec2.eu-central-1.amazonaws.com" {
		t.Errorf("unrouted host %q", h)
	}
	aws.Close()
	api.Close()
}

// The plain port routes by the Host of the first request and replays it
// whole to the service; an unclaimed Host is reported and closed.
func TestMuxRoutesPlainByHost(t *testing.T) {
	unrouted := make(chan string, 1)
	m, err := Listen("127.0.0.1:0", &tls.Config{}, func(host, _ string) { unrouted <- host })
	if err != nil {
		t.Fatal(err)
	}
	if err := m.ListenPlain("127.0.0.1:0"); err != nil {
		t.Fatal(err)
	}
	api, _ := m.Add("http", []string{"api.stripe.com"})
	defer api.Close()
	addr := m.plain[0].Addr().String()
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, r.Host+r.URL.Path+fmt.Sprint(r.TLS == nil))
	})}
	go srv.Serve(api)
	defer srv.Close()

	// routing is per connection, so every request gets its own
	c := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 5 * time.Second}
	req, _ := http.NewRequest("GET", "http://"+addr+"/v1/balance", nil)
	req.Host = "api.stripe.com:80"
	resp, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(b) != "api.stripe.com:80/v1/balancetrue" {
		t.Errorf("service got %q", b)
	}
	req.Host = "evil.example"
	if _, err := c.Do(req); err == nil {
		t.Error("an unclaimed Host must be closed")
	}
	select {
	case h := <-unrouted:
		if h != "evil.example" {
			t.Errorf("unrouted host %q", h)
		}
	case <-time.After(5 * time.Second):
		t.Error("unclaimed Host not reported")
	}
}
