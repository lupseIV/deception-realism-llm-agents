package rdp

import (
	"context"
	"crypto/tls"
	"encoding/binary"
	"io"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/assemble"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/facts"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/master"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/ntlm"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/traplog"
)

type testRuntime struct{ addr string }

func (*testRuntime) WriteFile(context.Context, string, []byte, time.Time) error  { return nil }
func (*testRuntime) AppendFile(context.Context, string, []byte, time.Time) error { return nil }
func (r *testRuntime) ListenTCP(context.Context, string, int) (net.Listener, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err == nil {
		r.addr = ln.Addr().String()
	}
	return ln, err
}

type events struct {
	mu sync.Mutex
	ev []traplog.Event
}

func (e *events) emit(ev traplog.Event) { e.mu.Lock(); e.ev = append(e.ev, ev); e.mu.Unlock() }

func (e *events) all() []traplog.Event {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]traplog.Event{}, e.ev...)
}

const planted = "Summer2024!"

// in plants rdp-credentials "rdp" as rdpcreds does at high realism.
func in(mode string) facts.Facts {
	f := facts.Facts{
		master.RealismKey:                           mode,
		facts.RunSeed:                               "7",
		facts.TokenKey("rdp", facts.TokenType):      "rdp-credentials",
		facts.TokenKey("rdp", facts.TokenRDPUser):   "alice",
		facts.TokenKey("rdp", facts.TokenRDPDomain): "ACME",
		facts.TokenKey("aws", facts.TokenType):      "aws-credentials",
	}
	f.Secret(facts.TokenKey("rdp", facts.TokenRDPPassword), planted)
	return f
}

func start(t *testing.T, mode, bind string) (*testRuntime, *events) {
	t.Helper()
	l, _ := New(assemble.LayerSpec{ID: "ts", Bind: bind})
	if _, err := l.Build(context.Background(), in(mode)); err != nil {
		t.Fatal(err)
	}
	rt, ev := &testRuntime{}, &events{}
	svc := l.(master.Service)
	if err := svc.Start(context.Background(), rt, ev.emit); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = svc.Stop(context.Background()) })
	return rt, ev
}

// connect sends an X.224 Connection Request with cookie and the requested
// protocols, and returns the RDP_NEG_RSP / RDP_NEG_FAILURE type and value.
func connect(t *testing.T, addr, cookie string, protocols uint32) (net.Conn, byte, uint32) {
	t.Helper()
	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	_ = c.SetDeadline(time.Now().Add(5 * time.Second))
	v := []byte{}
	if cookie != "" {
		v = append(v, "Cookie: mstshash="+cookie+"\r\n"...)
	}
	v = binary.LittleEndian.AppendUint32(append(v, 1, 0, 8, 0), protocols)
	if err := writeTPKT(c, append([]byte{byte(6 + len(v)), 0xe0, 0, 0, 0, 0, 0}, v...)); err != nil {
		t.Fatal(err)
	}
	cc, err := readTPKT(c)
	if err != nil || len(cc) != 15 || cc[1] != 0xd0 {
		t.Fatalf("connection confirm % x: %v", cc, err)
	}
	return c, cc[7], binary.LittleEndian.Uint32(cc[11:])
}

// nla runs CredSSP with an NTLMv2 login and returns the server's errorCode.
func nla(t *testing.T, c net.Conn, user, domain, password string) uint32 {
	t.Helper()
	tc := tls.Client(c, &tls.Config{InsecureSkipVerify: true})
	if err := tc.Handshake(); err != nil {
		t.Fatal(err)
	}
	if cn := tc.ConnectionState().PeerCertificates[0].Subject.CommonName; !strings.HasSuffix(cn, ".acme.local") {
		t.Fatalf("certificate CN %q", cn)
	}
	if err := writeTSRequest(tc, tsRequest{Version: 6, NegoTokens: []negoToken{{ntlm.Negotiate()}}}); err != nil {
		t.Fatal(err)
	}
	resp, err := readTSRequest(tc)
	if err != nil || len(resp.NegoTokens) != 1 || ntlm.Type(resp.NegoTokens[0].Token) != 2 {
		t.Fatalf("challenge %+v: %v", resp, err)
	}
	chal := resp.NegoTokens[0].Token[24:32]
	auth := ntlm.Authenticate(user, domain, password, chal)
	if err := writeTSRequest(tc, tsRequest{Version: 6, NegoTokens: []negoToken{{auth}}, PubKeyAuth: make([]byte, 32)}); err != nil {
		t.Fatal(err)
	}
	if resp, err = readTSRequest(tc); err != nil {
		t.Fatal(err)
	}
	return uint32(resp.ErrorCode)
}

func TestGenericDeniesAndLogsLogins(t *testing.T) {
	rt, ev := start(t, "generic", "rdp")

	c, typ, sel := connect(t, rt.addr, "alice", protoSSL|protoHybrid|8)
	if typ != 2 || sel != protoHybrid {
		t.Fatalf("negotiation response %d/%d, want NLA selected", typ, sel)
	}
	if code := nla(t, c, "alice", "ACME", planted); code != logonFailure {
		t.Fatalf("planted login: errorCode %#x", code)
	}
	c, _, _ = connect(t, rt.addr, "", protoSSL|protoHybrid)
	if code := nla(t, c, "administrator", "ACME", "P@ssw0rd"); code != logonFailure {
		t.Fatalf("wrong login: errorCode %#x", code)
	}
	// a client that does not offer NLA is told the server requires it
	if _, typ, code := connect(t, rt.addr, "nmap", protoSSL); typ != 3 || code != hybridRequired {
		t.Fatalf("ssl only: %d/%d", typ, code)
	}
	time.Sleep(50 * time.Millisecond)

	var got []string
	for _, e := range ev.all() {
		if e.Kind == traplog.Use || e.Kind == traplog.Auth {
			got = append(got, string(e.Kind)+" "+e.Username+" "+e.Auth+" "+e.TokenID)
		}
		if strings.Contains(e.Username+e.Command+e.Path, planted) {
			t.Fatalf("password logged: %+v", e)
		}
	}
	want := []string{"auth alice mstshash ", `use ACME\alice ntlmv2 rdp`, `auth ACME\administrator ntlmv2 `, "auth nmap mstshash "}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("events %q, want %q", got, want)
	}
}

func TestRefused(t *testing.T) {
	rt, ev := start(t, "refused", "")
	c, err := net.Dial("tcp", rt.addr)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err := c.Read(make([]byte, 1)); err == nil {
		t.Fatal("refused connection answered")
	}
	time.Sleep(50 * time.Millisecond)
	if e := ev.all(); len(e) != 1 || e[0].Kind != traplog.Connect {
		t.Fatalf("events %+v", e)
	}
}

func TestFaithfulAcceptsTheBoundLoginAndRelays(t *testing.T) {
	ml, _ := New(assemble.LayerSpec{ID: "ts", Bind: "rdp"})
	if _, err := ml.Build(context.Background(), in("faithful")); err != nil {
		t.Fatal(err)
	}
	l, rt, ev := ml.(*Layer), &testRuntime{}, &events{}
	server, err := net.Listen("tcp", "127.0.0.1:0") // stands in for xrdp: TLS only, greets once connected
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	go func() {
		c, err := server.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		if _, err := readTPKT(c); err == nil && writeTPKT(c, confirm(2, protoSSL)) == nil {
			_, _ = tls.Server(c, l.tls).Write([]byte("xrdp"))
		}
	}()
	l.backend = server.Addr().String()
	if err := l.Start(context.Background(), rt, ev.emit); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Stop(context.Background()) })
	c, typ, sel := connect(t, rt.addr, "", protoSSL|protoHybrid)
	if typ != 2 || sel != protoHybrid {
		t.Fatalf("negotiation response %d/%d", typ, sel)
	}
	tc := tls.Client(c, &tls.Config{InsecureSkipVerify: true})
	if err := writeTSRequest(tc, tsRequest{Version: 6, NegoTokens: []negoToken{{ntlm.Negotiate()}}}); err != nil {
		t.Fatal(err)
	}
	resp, err := readTSRequest(tc)
	if err != nil {
		t.Fatal(err)
	}
	auth := ntlm.Authenticate("alice", "ACME", planted, resp.NegoTokens[0].Token[24:32])
	s, err := ntlm.ClientSession(auth, planted)
	if err != nil {
		t.Fatal(err)
	}
	nonce := make([]byte, 32)
	_ = writeTSRequest(tc, tsRequest{Version: 6, NegoTokens: []negoToken{{auth}}, PubKeyAuth: s.Seal([]byte("key")), ClientNonce: nonce})
	if resp, err = readTSRequest(tc); err != nil || resp.ErrorCode != 0 {
		t.Fatalf("login not accepted: %+v %v", resp, err)
	}
	if h, err := s.Open(resp.PubKeyAuth); err != nil || len(h) != 32 {
		t.Fatalf("server key: %d bytes, %v", len(h), err)
	}
	_ = writeTSRequest(tc, tsRequest{Version: 6, AuthInfo: s.Seal([]byte("credentials"))})
	var result [4]byte
	if _, err := io.ReadFull(tc, result[:]); err != nil || string(result[:]) != "xrdp" {
		t.Fatalf("not relayed: %q %v", result, err)
	}

	c, _, _ = connect(t, rt.addr, "", protoHybrid)
	if code := nla(t, c, "alice", "ACME", "guess"); code != logonFailure {
		t.Fatalf("wrong login: errorCode %#x", code)
	}
	var use int
	for _, e := range ev.all() {
		if e.Kind == traplog.Use && e.TokenID == "rdp" && e.Mode == "faithful" {
			use++
		}
	}
	if use != 1 {
		t.Fatalf("%d use events", use)
	}
}

func TestBuildRejects(t *testing.T) {
	for name, tc := range map[string]struct{ mode, bind, want string }{
		"unknown mode":  {"loud", "", "unknown network realism"},
		"wrong binding": {"generic", "aws", "not rdp-credentials"},
	} {
		l, _ := New(assemble.LayerSpec{ID: "ts", Bind: tc.bind})
		if _, err := l.Build(context.Background(), in(tc.mode)); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %v, want %q", name, err, tc.want)
		}
	}
}
