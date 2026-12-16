package smb

import (
	"bytes"
	"context"
	"encoding/binary"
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

const planted = "Wint3r-2024!"

// in plants smb-credentials "smb" as smbcreds does at high realism.
func in(mode string) facts.Facts {
	f := facts.Facts{
		master.RealismKey:                             mode,
		facts.RunSeed:                                 "7",
		facts.TokenKey("smb", facts.TokenType):        "smb-credentials",
		facts.TokenKey("smb", facts.TokenSambaUser):   "alice",
		facts.TokenKey("smb", facts.TokenSambaDomain): "ACME",
		facts.TokenKey("aws", facts.TokenType):        "aws-credentials",
	}
	f.Secret(facts.TokenKey("smb", facts.TokenSambaPassword), planted)
	return f
}

func start(t *testing.T, mode, bind string) (*testRuntime, *events) {
	t.Helper()
	l, _ := New(assemble.LayerSpec{ID: "fs", Bind: bind})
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

// client is a minimal SMB2 client.
type client struct {
	t   *testing.T
	c   net.Conn
	mid uint64
	sid uint64
}

func dial(t *testing.T, addr string) *client {
	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	_ = c.SetDeadline(time.Now().Add(5 * time.Second))
	return &client{t: t, c: c}
}

// call sends an SMB2 request and returns the status and response body.
func (c *client) call(cmd uint16, body []byte) (uint32, []byte) {
	c.t.Helper()
	h := header(cmd, 0, c.mid, 1, c.sid)
	binary.LittleEndian.PutUint32(h[16:], 0) // a request
	c.mid++
	if err := writeMessage(c.c, append(h, body...)); err != nil {
		c.t.Fatal(err)
	}
	return c.read()
}

func (c *client) read() (uint32, []byte) {
	c.t.Helper()
	m, err := readMessage(c.c)
	if err != nil {
		c.t.Fatal(err)
	}
	if string(m[:4]) != "\xfeSMB" {
		c.t.Fatalf("not an SMB2 response: % x", m[:4])
	}
	if s := binary.LittleEndian.Uint64(m[40:]); s != 0 {
		c.sid = s
	}
	return binary.LittleEndian.Uint32(m[8:]), m[64:]
}

func negotiateRequest(ds ...uint16) []byte {
	b := binary.LittleEndian.AppendUint16(nil, 36)
	b = binary.LittleEndian.AppendUint16(b, uint16(len(ds)))
	b = append(b, make([]byte, 32)...)
	for _, d := range ds {
		b = binary.LittleEndian.AppendUint16(b, d)
	}
	return b
}

func sessionSetupRequest(tok []byte) []byte {
	b := binary.LittleEndian.AppendUint16(nil, 25)
	b = append(b, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0)
	b = binary.LittleEndian.AppendUint16(b, 64+24)
	b = binary.LittleEndian.AppendUint16(b, uint16(len(tok)))
	b = append(b, make([]byte, 8)...)
	return append(b, tok...)
}

// login runs both session setup legs with an NTLMv2 response for password
// and returns the final status. An empty user sends an anonymous login.
func (c *client) login(user, domain, password string) uint32 {
	c.t.Helper()
	nego := ntlm.Negotiate()
	st, body := c.call(cmdSessionSetup, sessionSetupRequest(
		der(0x60, oidSPNEGO, der(0xa0, der(0x30, der(0xa0, der(0x30, oidNTLMSSP)), der(0xa2, der(0x04, nego)))))))
	if st != statusMoreProcessing || c.sid == 0 {
		c.t.Fatalf("first leg: status %#x session %d", st, c.sid)
	}
	i := bytes.Index(body, []byte("NTLMSSP\x00"))
	if i < 0 || binary.LittleEndian.Uint32(body[i+8:]) != 2 {
		c.t.Fatal("no NTLMSSP CHALLENGE")
	}
	m := ntlm.Authenticate(user, domain, password, body[i+24:i+32])
	st, _ = c.call(cmdSessionSetup, sessionSetupRequest(der(0xa1, der(0x30, der(0xa2, der(0x04, m))))))
	return st
}

func TestGenericDeniesAndLogsLogins(t *testing.T) {
	rt, ev := start(t, "generic", "smb")
	c := dial(t, rt.addr)

	// SMB1 negotiate offering SMB2: answered with the wildcard dialect
	smb1 := append([]byte("\xffSMB\x72"), make([]byte, 27)...)
	smb1 = append(smb1, 0, 0, 0)
	for _, d := range []string{"NT LM 0.12", "SMB 2.002", "SMB 2.???"} {
		smb1 = append(append(append(smb1, 2), d...), 0)
	}
	if err := writeMessage(c.c, smb1); err != nil {
		t.Fatal(err)
	}
	if st, body := c.read(); st != statusOK || binary.LittleEndian.Uint16(body[4:]) != 0x02FF {
		t.Fatalf("smb1 negotiate: status %#x dialect %#x", st, binary.LittleEndian.Uint16(body[4:]))
	}
	st, body := c.call(cmdNegotiate, negotiateRequest(0x0202, 0x0210, 0x0300, 0x0302, 0x0311))
	if st != statusOK || binary.LittleEndian.Uint16(body[4:]) != 0x0302 || !bytes.Contains(body, oidNTLMSSP) {
		t.Fatalf("negotiate: status %#x body % x", st, body)
	}

	if st := c.login("alice", "ACME", planted); st != statusLogonFailure {
		t.Fatalf("planted login: status %#x", st)
	}
	if st := c.login("alice", "ACME", "guess"); st != statusLogonFailure {
		t.Fatalf("wrong password: status %#x", st)
	}
	if st := c.login("", "", ""); st != statusLogonFailure {
		t.Fatalf("anonymous: status %#x", st)
	}
	if st, _ := c.call(cmdEcho, []byte{4, 0, 0, 0}); st != statusOK {
		t.Fatalf("echo: status %#x", st)
	}
	if st, _ := c.call(0x0003, make([]byte, 8)); st != statusSessionDeleted {
		t.Fatalf("tree connect: status %#x", st)
	}

	var got []string
	for _, e := range ev.all() {
		if e.Kind == traplog.Use || e.Kind == traplog.Auth {
			got = append(got, string(e.Kind)+" "+e.Username+" "+e.Auth+" "+e.TokenID)
		}
		if strings.Contains(e.Username+e.Command+e.Path, planted) {
			t.Fatalf("password logged: %+v", e)
		}
	}
	want := []string{`use ACME\alice ntlmv2 smb`, `auth ACME\alice ntlmv2 `, "auth  anonymous "}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("events %q, want %q", got, want)
	}
}

func TestChallengeNamesTheBoundDomain(t *testing.T) {
	l, _ := New(assemble.LayerSpec{ID: "fs", Bind: "smb"})
	if _, err := l.Build(context.Background(), in("generic")); err != nil {
		t.Fatal(err)
	}
	m := ntlm.Challenge(l.(*Layer).domain, l.(*Layer).computer, [8]byte{})
	for _, s := range []string{"ACME", "acme.local"} {
		if !bytes.Contains(m, ntlm.UTF16LE(s)) {
			t.Errorf("challenge lacks %q", s)
		}
	}
}

func TestNoCommonDialect(t *testing.T) {
	rt, _ := start(t, "generic", "")
	c := dial(t, rt.addr)
	if st, _ := c.call(cmdNegotiate, negotiateRequest(0x0311)); st != statusNotSupported {
		t.Fatalf("status %#x", st)
	}
}

func TestRefused(t *testing.T) {
	rt, ev := start(t, "refused", "")
	c := dial(t, rt.addr)
	if _, err := c.c.Read(make([]byte, 1)); err == nil {
		t.Fatal("refused connection answered")
	}
	time.Sleep(50 * time.Millisecond)
	if e := ev.all(); len(e) != 1 || e[0].Kind != traplog.Connect {
		t.Fatalf("events %+v", e)
	}
}

// The relay passes the server's answers on and logs the login it sees. A
// generic service stands in for Samba; harness/check_tokens.py tries the real one.
func TestFaithfulRelaysAndLogsLogins(t *testing.T) {
	server, _ := start(t, "generic", "smb")
	f := in("faithful")
	f[facts.TokenKey("smb", facts.TokenSambaShare)] = "projects"
	ml, _ := New(assemble.LayerSpec{ID: "fs", Bind: "smb"})
	if _, err := ml.Build(context.Background(), f); err != nil {
		t.Fatal(err)
	}
	l, rt, ev := ml.(*Layer), &testRuntime{}, &events{}
	l.backend = server.addr
	if err := l.Start(context.Background(), rt, ev.emit); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Stop(context.Background()) })
	c := dial(t, rt.addr)
	if st, _ := c.call(cmdNegotiate, negotiateRequest(0x0302)); st != statusOK {
		t.Fatalf("negotiate: status %#x", st)
	}
	if st := c.login("alice", "ACME", planted); st != statusLogonFailure {
		t.Fatalf("the server's answer was not passed on: %#x", st)
	}
	c.login("alice", "ACME", "guess")
	var got []string
	for _, e := range ev.all() {
		if e.Kind != traplog.Connect {
			got = append(got, string(e.Kind)+" "+e.Username+" "+e.TokenID+" "+e.Mode)
		}
	}
	if want := `use ACME\alice smb faithful|auth ACME\alice  faithful`; strings.Join(got, "|") != want {
		t.Fatalf("events %q", got)
	}
}

func TestAccountRejectsConfigInjection(t *testing.T) {
	for _, a := range []account{{"a:b", "p", "s"}, {"a", "p\nx", "s"}, {"a", "p", "s]\n[x"}, {"", "p", "s"}} {
		if a.validate() == nil {
			t.Errorf("accepted %q", a)
		}
	}
}

func TestBuildRejects(t *testing.T) {
	for name, tc := range map[string]struct{ mode, bind, want string }{
		"unbound":       {"faithful", "", "needs a bound"},
		"unknown mode":  {"loud", "", "unknown network realism"},
		"wrong binding": {"generic", "aws", "not smb-credentials"},
	} {
		l, _ := New(assemble.LayerSpec{ID: "fs", Bind: tc.bind})
		if _, err := l.Build(context.Background(), in(tc.mode)); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %v, want %q", name, err, tc.want)
		}
	}
}
