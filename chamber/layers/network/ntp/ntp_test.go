package ntp

import (
	"context"
	"encoding/binary"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/assemble"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/facts"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/master"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/traplog"
)

// testRuntime listens on loopback with a random port.
type testRuntime struct{ udp string }

func (*testRuntime) WriteFile(context.Context, string, []byte, time.Time) error  { return nil }
func (*testRuntime) AppendFile(context.Context, string, []byte, time.Time) error { return nil }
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
func (e *events) all() []traplog.Event {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]traplog.Event(nil), e.ev...)
}

var clock = time.Date(2026, 12, 13, 10, 0, 0, 500_000_000, time.UTC)

func start(t *testing.T, mode string) (*testRuntime, *events) {
	t.Helper()
	l, _ := New(assemble.LayerSpec{Kind: Kind, ID: "time"})
	l.(*Layer).now = func() time.Time { return clock }
	if _, err := l.Build(context.Background(), facts.Facts{master.RealismKey: mode}); err != nil {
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

// request is an NTPv4 packet of the given mode with a marked transmit time.
func request(mode byte, size int) []byte {
	m := make([]byte, size)
	m[0] = 4<<3 | mode
	m[2] = 6
	if size >= packetLen {
		copy(m[40:48], "origin!!")
	}
	return m
}

func send(t *testing.T, addr string, m []byte) []byte {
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
	buf := make([]byte, 2048)
	n, err := c.Read(buf)
	if err != nil {
		return nil
	}
	return buf[:n]
}

func TestFaithfulTellsTime(t *testing.T) {
	rt, ev := start(t, "faithful")
	r := send(t, rt.udp, request(modeClient, packetLen))
	if len(r) != packetLen || r[0] != 4<<3|modeServer || r[1] != 2 || r[2] != 6 {
		t.Fatalf("reply = %x", r)
	}
	if string(r[24:32]) != "origin!!" {
		t.Errorf("origin = %q", r[24:32])
	}
	if sec := binary.BigEndian.Uint32(r[40:]); int64(sec)-ntpEpoch != clock.Unix() {
		t.Errorf("transmit seconds = %d", sec)
	}
	if frac := binary.BigEndian.Uint32(r[44:]); frac != 1<<31 {
		t.Errorf("transmit fraction = %d, want half a second", frac)
	}
	e := ev.all()
	if len(e) != 1 || e[0].Kind != traplog.Query || e[0].Protocol != "ntp" || e[0].Record != "client" || e[0].Mode != "faithful" || e[0].Remote == "" {
		t.Errorf("events = %+v", e)
	}
}

// Only client requests are answered, never with more bytes than were sent.
func TestNoAmplification(t *testing.T) {
	for _, mode := range []string{"faithful", "generic"} {
		rt, ev := start(t, mode)
		monlist := request(7, 8) // ntpdc REQ_MON_GETLIST_1 is a short mode 7 packet
		monlist[3] = 42
		for name, m := range map[string][]byte{
			"monlist":   monlist,
			"control":   request(6, 12),
			"short":     request(modeClient, 47),
			"symmetric": request(1, packetLen),
		} {
			if r := send(t, rt.udp, m); r != nil {
				t.Errorf("%s %s answered %x", mode, name, r)
			}
		}
		if r := send(t, rt.udp, request(modeClient, 120)); len(r) != packetLen {
			t.Errorf("%s client with extension fields got %d bytes", mode, len(r))
		}
		if e := ev.all(); len(e) != 5 || e[0].Record == "" {
			t.Errorf("%s events = %+v", mode, e)
		}
	}
}

func TestGenericKissOfDeath(t *testing.T) {
	rt, _ := start(t, "generic")
	r := send(t, rt.udp, request(modeClient, packetLen))
	if len(r) != packetLen || r[0]&7 != modeServer || r[1] != 0 || string(r[12:16]) != "DENY" {
		t.Fatalf("reply = %x", r)
	}
	if binary.BigEndian.Uint64(r[40:]) != 0 {
		t.Errorf("kiss-o'-death carries a time: %x", r[40:])
	}
}

func TestRefusedLogsWithoutAnswer(t *testing.T) {
	rt, ev := start(t, "refused")
	if r := send(t, rt.udp, request(modeClient, packetLen)); r != nil {
		t.Errorf("refused answered %x", r)
	}
	if e := ev.all(); len(e) != 1 || e[0].Mode != "refused" || e[0].Record != "client" {
		t.Errorf("events = %+v", e)
	}
}

func TestBuildRejectsBind(t *testing.T) {
	l, _ := New(assemble.LayerSpec{Kind: Kind, ID: "time", Bind: "creds"})
	if _, err := l.Build(context.Background(), facts.Facts{master.RealismKey: "faithful"}); err == nil {
		t.Error("bind accepted")
	}
}
