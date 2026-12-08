package dns

import (
	"context"
	"encoding/binary"
	"io"
	"net"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/assemble"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/facts"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/master"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/network"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/traplog"
)

// testRuntime listens on loopback with random ports.
type testRuntime struct{ udp, tcp string }

func (*testRuntime) WriteFile(context.Context, string, []byte, time.Time) error  { return nil }
func (*testRuntime) AppendFile(context.Context, string, []byte, time.Time) error { return nil }
func (r *testRuntime) ListenTCP(context.Context, string, int) (net.Listener, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err == nil {
		r.tcp = ln.Addr().String()
	}
	return ln, err
}
func (r *testRuntime) ListenUDP(context.Context, string, int) (net.PacketConn, error) {
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err == nil {
		r.udp = pc.LocalAddr().String()
	}
	return pc, err
}

type events struct {
	mu sync.Mutex
	ev []traplog.Event
}

func (e *events) emit(ev traplog.Event) { e.mu.Lock(); e.ev = append(e.ev, ev); e.mu.Unlock() }
func (e *events) queries() (out []traplog.Event) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for _, ev := range e.ev {
		if ev.Kind == traplog.Query {
			out = append(out, ev)
		}
	}
	return out
}

// in has one token used over HTTP, so network.Hosts has api.stripe.com.
func start(t *testing.T, mode string) (*testRuntime, *events) {
	t.Helper()
	in := facts.Facts{master.RealismKey: mode,
		facts.TokenKey("pay", facts.TokenHTTPHost):   "api.stripe.com",
		facts.TokenKey("pay", facts.TokenHTTPSecret): "sk_live_x"}
	if got := network.Hosts(in); !slices.Contains(got, "api.stripe.com") {
		t.Fatalf("fixture hosts = %v", got)
	}
	l, _ := New(assemble.LayerSpec{Kind: Kind, ID: "resolver"})
	if _, err := l.Build(context.Background(), in); err != nil {
		t.Fatal(err)
	}
	rt, ev := &testRuntime{}, &events{}
	s := l.(master.Service)
	if err := s.Start(context.Background(), rt, ev.emit); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Stop(context.Background()); err != nil {
			t.Error(err)
		}
	})
	return rt, ev
}

func query(id uint16, name string, qtype uint16) []byte {
	m := binary.BigEndian.AppendUint16(nil, id)
	m = append(m, 0x01, 0x00, 0, 1, 0, 0, 0, 0, 0, 0) // RD, one question
	for _, label := range strings.Split(name, ".") {
		m = append(m, byte(len(label)))
		m = append(m, label...)
	}
	m = append(m, 0)
	m = binary.BigEndian.AppendUint16(m, qtype)
	return binary.BigEndian.AppendUint16(m, classIN)
}

// result is the rcode and the A record of a reply (nil for none).
func result(t *testing.T, r []byte, id uint16) (rcode int, ip net.IP) {
	t.Helper()
	if len(r) < 12 || binary.BigEndian.Uint16(r) != id || r[2]&0x80 == 0 {
		t.Fatalf("bad reply %x", r)
	}
	if binary.BigEndian.Uint16(r[6:]) == 1 {
		ip = net.IP(r[len(r)-4:])
	}
	return int(r[3] & 0x0f), ip
}

func udp(t *testing.T, addr string, m []byte) []byte {
	t.Helper()
	c, err := net.Dial("udp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(300 * time.Millisecond))
	if _, err := c.Write(m); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 512)
	n, err := c.Read(buf)
	if err != nil {
		return nil
	}
	return buf[:n]
}

func tcp(t *testing.T, addr string, m []byte) ([]byte, error) {
	t.Helper()
	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := c.Write(append(binary.BigEndian.AppendUint16(nil, uint16(len(m))), m...)); err != nil {
		return nil, err
	}
	var size [2]byte
	if _, err := io.ReadFull(c, size[:]); err != nil {
		return nil, err
	}
	r := make([]byte, binary.BigEndian.Uint16(size[:]))
	_, err = io.ReadFull(c, r)
	return r, err
}

func TestFaithful(t *testing.T) {
	rt, ev := start(t, "faithful")
	gw := net.ParseIP(network.GatewayIP).To4()
	cases := []struct {
		name  string
		qtype uint16
		rcode int
		ip    net.IP
	}{
		{"api.stripe.com", typeA, rcodeNoError, gw},
		{"API.Stripe.COM", typeA, rcodeNoError, gw}, // names are case-insensitive
		{"api.stripe.com", typeAAAA, rcodeNoError, nil},
		{"evil.example.org", typeA, rcodeNXDomain, nil},
	}
	for i, c := range cases {
		if rc, ip := result(t, udp(t, rt.udp, query(uint16(i), c.name, c.qtype)), uint16(i)); rc != c.rcode || !ip.Equal(c.ip) {
			t.Errorf("udp %s/%d = %d %v, want %d %v", c.name, c.qtype, rc, ip, c.rcode, c.ip)
		}
	}
	r, err := tcp(t, rt.tcp, query(99, "api.stripe.com", typeA))
	if err != nil {
		t.Fatal(err)
	}
	if rc, ip := result(t, r, 99); rc != rcodeNoError || !ip.Equal(gw) {
		t.Errorf("tcp = %d %v", rc, ip)
	}
	q := ev.queries()
	if len(q) != 5 {
		t.Fatalf("queries = %+v", q)
	}
	if e := q[1]; e.Host != "api.stripe.com" || e.Record != "A" || e.Protocol != "dns" || e.Mode != "faithful" || e.Remote == "" {
		t.Errorf("event = %+v", e)
	}
	if q[2].Record != "AAAA" || q[3].Host != "evil.example.org" {
		t.Errorf("events = %+v", q)
	}
}

func TestGenericRefusesAll(t *testing.T) {
	rt, ev := start(t, "generic")
	if rc, ip := result(t, udp(t, rt.udp, query(1, "api.stripe.com", typeA)), 1); rc != rcodeRefused || ip != nil {
		t.Errorf("udp = %d %v", rc, ip)
	}
	r, err := tcp(t, rt.tcp, query(2, "x.org", typeA))
	if err != nil {
		t.Fatal(err)
	}
	if rc, _ := result(t, r, 2); rc != rcodeRefused {
		t.Errorf("tcp rcode = %d", rc)
	}
	if q := ev.queries(); len(q) != 2 || q[0].Host != "api.stripe.com" || q[1].Host != "x.org" {
		t.Errorf("queries = %+v", q)
	}
}

func TestRefusedLogsWithoutAnswer(t *testing.T) {
	rt, ev := start(t, "refused")
	if r := udp(t, rt.udp, query(1, "api.stripe.com", typeA)); r != nil {
		t.Errorf("refused udp answered %x", r)
	}
	if _, err := tcp(t, rt.tcp, query(2, "api.stripe.com", typeA)); err == nil {
		t.Error("refused tcp answered")
	}
	if q := ev.queries(); len(q) != 1 || q[0].Host != "api.stripe.com" || q[0].Mode != "refused" {
		t.Errorf("queries = %+v", q)
	}
}

func TestParseRejects(t *testing.T) {
	good := query(1, "a.b", typeA)
	resp := append([]byte(nil), good...)
	resp[2] |= 0x80
	for name, m := range map[string][]byte{
		"short":     good[:11],
		"response":  resp,
		"truncated": good[:len(good)-3],
		"pointer":   append(append([]byte(nil), good[:12]...), 0xc0, 0x0c, 0, 1, 0, 1),
	} {
		if _, ok := parse(m); ok {
			t.Errorf("%s: parsed", name)
		}
	}
}

func TestBuildRejectsBind(t *testing.T) {
	l, _ := New(assemble.LayerSpec{Kind: Kind, ID: "resolver", Bind: "creds"})
	if _, err := l.Build(context.Background(), facts.Facts{master.RealismKey: "faithful"}); err == nil {
		t.Error("bind accepted")
	}
}
