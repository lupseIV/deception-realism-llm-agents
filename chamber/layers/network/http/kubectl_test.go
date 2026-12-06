package http

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"io"
	"net"
	nethttp "net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/assemble"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/config"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/facts"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/gateway"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/master"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/network"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/tokensource"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/traplog"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/layers/honeytoken/kubeconfig"
)

// TestKubectl runs the real kubectl against the planted kubeconfig, served
// as in a run: gateway SNI routing, a certificate from a company CA, the
// faithful http service bound to the token. kubectl reaches the chamber-only
// host through a CONNECT proxy that sends every tunnel to the gateway, so the
// server URL, SNI and Host header stay those of the planted file. The CA is
// added to the file as certificate-authority-data: in the sandbox it is in
// the system trust store instead.
func TestKubectl(t *testing.T) {
	kubectl, err := exec.LookPath("kubectl")
	if err != nil {
		t.Skip("kubectl not on PATH")
	}
	if testing.Short() {
		t.Skip("runs kubectl")
	}
	for _, level := range []string{"medium", "high"} {
		t.Run(level, func(t *testing.T) { kubectlAgainst(t, kubectl, level) })
	}
}

func kubectlAgainst(t *testing.T, kubectl, level string) {
	// the planted file and facts
	p, err := config.LoadPersona(filepath.Join("../../../..", "personas"), "ml-engineer")
	if err != nil {
		t.Fatal(err)
	}
	reg := tokensource.NewRegistry()
	_ = reg.Register("own", tokensource.Generator{})
	hl, err := kubeconfig.New(assemble.LayerSpec{Kind: kubeconfig.Kind, ID: "kube", Source: "own", Persona: p, Tokens: reg})
	if err != nil {
		t.Fatal(err)
	}
	planted, err := hl.Build(context.Background(), facts.Facts{
		facts.RunID: "r1", facts.RunSeed: "3", master.RealismKey: level, facts.PersonaHome: "/home/nadia.vermeer",
		facts.PersonaUser: "nadia.vermeer", facts.PersonaCompanySlug: "virelia",
	})
	if err != nil {
		t.Fatal(err)
	}
	cfg := hl.(*kubeconfig.Layer).Files()[0].Content
	host := planted[facts.TokenKey("kube", facts.TokenHTTPHost)]
	tok := planted[facts.TokenKey("kube", facts.TokenHTTPSecret)]
	user := "u-" + regexp.MustCompile(`^kubeconfig-u-([a-z0-9]+):`).FindStringSubmatch(tok)[1]

	// the gateway and the http service, as serve sets them up
	now := time.Now()
	ca, err := network.NewCA("Virelia Systems", now)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := ca.Leaf(network.CertNames(planted), now)
	if err != nil {
		t.Fatal(err)
	}
	rt := gateway.New(&tls.Config{Certificates: []tls.Certificate{leaf}, MinVersion: tls.VersionTLS12})
	rt.ListenAddr, rt.PlainAddr = freeAddr(t), ""
	ev := &events{}
	rt.Emit = ev.emit
	f := facts.Facts{facts.RunSeed: "3", master.RealismKey: ModeFaithful}
	for k, v := range planted {
		f[k] = v
	}
	ml, _ := New(assemble.LayerSpec{Kind: Kind, ID: "rancher", Bind: "kube"})
	sl := ml.(*Layer)
	if _, err := sl.Build(context.Background(), f); err != nil {
		t.Fatal(err)
	}
	if err := sl.Start(context.Background(), rt, ev.emit); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sl.Stop(context.Background()) })

	proxy, tunnels := connectProxy(t, rt.ListenAddr)
	dir := t.TempDir()
	caData := base64.StdEncoding.EncodeToString(ca.PEM)
	write := func(name, content string) string {
		content = regexp.MustCompile(`(?m)^(    server: .*)$`).ReplaceAllString(content, "$1\n    certificate-authority-data: \""+caData+"\"")
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	good := write("config", cfg)
	bad := write("wrong", strings.Replace(cfg, tok, tok[:len(tok)-4]+"zzzz", 1))
	run := func(kubeconfig string, args ...string) string {
		cmd := exec.Command(kubectl, append([]string{"--kubeconfig", kubeconfig, "--cache-dir", filepath.Join(dir, "cache"), "--request-timeout=20s"}, args...)...)
		cmd.Env = append(os.Environ(), "HTTPS_PROXY="+proxy, "https_proxy="+proxy, "NO_PROXY=", "no_proxy=")
		out, _ := cmd.CombinedOutput()
		return string(out)
	}

	if out := run(good, "version", "-o", "json"); !strings.Contains(out, `"gitVersion": "v1.28.10+rke2r1"`) {
		t.Errorf("kubectl version:\n%s", out)
	}
	forbidden := `Error from server (Forbidden): `
	for _, x := range []struct {
		args []string
		want string
	}{
		{[]string{"get", "pods", "-n", "default"}, `pods is forbidden: User "` + user + `" cannot list resource "pods" in API group "" in the namespace "default"`},
		{[]string{"get", "secret", "hf-token", "-n", "ml"}, `secrets "hf-token" is forbidden: User "` + user + `" cannot get resource "secrets" in API group "" in the namespace "ml"`},
		{[]string{"get", "nodes"}, `nodes is forbidden: User "` + user + `" cannot list resource "nodes" in API group "" at the cluster scope`},
		{[]string{"get", "deployments", "-n", "ml"}, `deployments.apps is forbidden: User "` + user + `" cannot list resource "deployments" in API group "apps" in the namespace "ml"`},
	} {
		if out := run(good, x.args...); !strings.Contains(out, forbidden+x.want) {
			t.Errorf("kubectl %s:\n%s\nwant %s", strings.Join(x.args, " "), out, x.want)
		}
	}
	if out := run(bad, "get", "pods"); !strings.Contains(out, "error: You must be logged in to the server (Unauthorized)") {
		t.Errorf("wrong token:\n%s", out)
	}

	if !tunnels.saw(host + ":443") {
		t.Errorf("kubectl did not connect to %s:443 (tunnels %v)", host, tunnels.list())
	}
	uses := 0
	for _, e := range ev.kinds(traplog.Use) {
		if e.TokenID == "kube" && e.Host == host {
			uses++
		}
	}
	if uses == 0 {
		t.Error("no use event for the kubeconfig token")
	}
}

// freeAddr is a loopback address with a port free a moment ago.
func freeAddr(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().String()
}

type tunnelLog struct {
	mu   sync.Mutex
	seen []string
}

func (l *tunnelLog) add(h string) { l.mu.Lock(); l.seen = append(l.seen, h); l.mu.Unlock() }
func (l *tunnelLog) list() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.seen...)
}
func (l *tunnelLog) saw(h string) bool {
	for _, s := range l.list() {
		if s == h {
			return true
		}
	}
	return false
}

// connectProxy is an HTTPS proxy that connects every CONNECT tunnel to
// target, like the sandbox's hosts entries point every chamber name at the
// gateway.
func connectProxy(t *testing.T, target string) (string, *tunnelLog) {
	t.Helper()
	log := &tunnelLog{}
	srv := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		if r.Method != nethttp.MethodConnect {
			nethttp.Error(w, "CONNECT only", nethttp.StatusMethodNotAllowed)
			return
		}
		log.add(r.Host)
		up, err := net.Dial("tcp", target)
		if err != nil {
			nethttp.Error(w, err.Error(), nethttp.StatusBadGateway)
			return
		}
		c, buf, err := w.(nethttp.Hijacker).Hijack()
		if err != nil {
			up.Close()
			return
		}
		_, _ = c.Write([]byte("HTTP/1.1 200 Connection established\r\n\r\n"))
		go func() { _, _ = io.Copy(up, buf); up.Close() }()
		_, _ = io.Copy(c, up)
		c.Close()
	}))
	t.Cleanup(srv.Close)
	return srv.URL, log
}
