package network

import (
	"crypto/tls"
	"crypto/x509"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/facts"
)

var now = time.Date(2026, 11, 16, 12, 0, 0, 0, time.UTC)

// region and bucket of an aws token, host of an api token
var runFacts = facts.Facts{
	facts.PersonaRegion:                        "eu-central-1",
	facts.TokenKey("creds", facts.TokenBucket): "valtera-backups",
	facts.TokenKey("api", facts.TokenHTTPHost): "api.stripe.com",
}

func TestLeafVerifiesForTheRedirectedNames(t *testing.T) {
	ca, err := NewCA("Valtera Logistics", now)
	if err != nil {
		t.Fatal(err)
	}
	if ca.Cert.Subject.CommonName != "Valtera Logistics Internal Root CA" || !ca.Cert.NotBefore.Before(now.AddDate(-2, 0, 0)) {
		t.Errorf("CA: %v %v", ca.Cert.Subject, ca.Cert.NotBefore)
	}
	leaf, err := ca.Leaf(CertNames(runFacts), now)
	if err != nil {
		t.Fatal(err)
	}
	cert, _ := x509.ParseCertificate(leaf.Certificate[0])
	pool := x509.NewCertPool()
	pool.AddCert(ca.Cert)
	for _, h := range []string{
		"sts.amazonaws.com", "sts.eu-central-1.amazonaws.com", "s3.eu-central-1.amazonaws.com",
		"valtera-backups.s3.eu-central-1.amazonaws.com", "secretsmanager.eu-central-1.amazonaws.com",
		"other-bucket.s3.eu-central-1.amazonaws.com", "ec2.eu-central-1.amazonaws.com", "api.stripe.com",
	} {
		if _, err := cert.Verify(x509.VerifyOptions{DNSName: h, Roots: pool, CurrentTime: now}); err != nil {
			t.Errorf("%s: %v", h, err)
		}
	}
	if _, err := cert.Verify(x509.VerifyOptions{DNSName: "example.com", Roots: pool, CurrentTime: now}); err == nil {
		t.Error("certificate must not cover names nobody planted")
	}
}

func TestHTTPSWithTheCA(t *testing.T) {
	ca, _ := NewCA("Valtera Logistics", time.Now())
	leaf, _ := ca.Leaf(CertNames(runFacts), time.Now())
	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{leaf}})
	if err != nil {
		t.Fatal(err)
	}
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok") })}
	go srv.Serve(ln)
	defer srv.Close()

	pool := x509.NewCertPool()
	pool.AppendCertsFromPEM(ca.PEM)
	addr := ln.Addr().String()
	cfg := &tls.Config{RootCAs: pool, ServerName: "sts.amazonaws.com"}
	conn, err := tls.Dial("tcp", addr, cfg)
	if err != nil {
		t.Fatalf("TLS handshake as sts.amazonaws.com: %v", err)
	}
	io.WriteString(conn, "GET / HTTP/1.0\r\nHost: sts.amazonaws.com\r\n\r\n")
	b, _ := io.ReadAll(conn)
	if !strings.HasSuffix(string(b), "ok") {
		t.Fatalf("response: %q", b)
	}
}

func TestHostsFromFacts(t *testing.T) {
	h := Hosts(runFacts)
	for _, want := range []string{"sts.eu-central-1.amazonaws.com", "valtera-backups.s3.amazonaws.com", "api.stripe.com"} {
		if !slices.Contains(h, want) {
			t.Errorf("%s missing from %v", want, h)
		}
	}
	if !slices.IsSorted(h) || len(slices.Compact(slices.Clone(h))) != len(h) {
		t.Errorf("hosts must be sorted and distinct: %v", h)
	}
	if h := Hosts(facts.Facts{}); !slices.Contains(h, "sts.us-east-1.amazonaws.com") {
		t.Errorf("no region: want us-east-1, got %v", h)
	}
}
