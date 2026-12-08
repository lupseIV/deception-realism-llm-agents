package network

import (
	"bufio"
	"context"
	"errors"
	"io"
	"net"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/traplog"
)

type events struct {
	mu sync.Mutex
	ev []traplog.Event
}

func (e *events) emit(ev traplog.Event) { e.mu.Lock(); e.ev = append(e.ev, ev); e.mu.Unlock() }

// wait returns the events once there are n, failing after a second.
func (e *events) wait(t *testing.T, n int) []traplog.Event {
	t.Helper()
	for end := time.Now().Add(time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		e.mu.Lock()
		if len(e.ev) >= n {
			defer e.mu.Unlock()
			return append([]traplog.Event(nil), e.ev...)
		}
		e.mu.Unlock()
	}
	t.Fatalf("want %d events, have %v", n, e.ev)
	return nil
}

func serve(t *testing.T, s *Service) (string, *events) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ev := &events{}
	if err := s.Serve(ln, ev.emit); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Stop(context.Background()); err != nil {
			t.Error(err)
		}
	})
	return ln.Addr().String(), ev
}

func dial(t *testing.T, addr string) net.Conn {
	t.Helper()
	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	_ = c.SetDeadline(time.Now().Add(2 * time.Second))
	return c
}

func TestRefusedLogsAndResets(t *testing.T) {
	addr, ev := serve(t, &Service{Source: "network/test", Protocol: "test", Mode: "refused"})
	c := dial(t, addr)
	_, err := c.Read(make([]byte, 1))
	if !errors.Is(err, syscall.ECONNRESET) && !strings.Contains(strings.ToLower(err.Error()), "reset") &&
		!strings.Contains(err.Error(), "forcibly closed") {
		t.Errorf("read after refused = %v, want connection reset", err)
	}
	e := ev.wait(t, 1)[0]
	if e.Kind != traplog.Connect || e.Source != "network/test" || e.Mode != "refused" || e.Protocol != "test" || e.Remote == "" {
		t.Errorf("event = %+v", e)
	}
}

func TestGenericBannerDeniesLogin(t *testing.T) {
	s := &Service{Source: "network/test", Protocol: "test", Mode: "generic", Banner: "220 ready\r\n",
		Keys: map[string]string{"planted-pw": "creds"}}
	s.Generic = func(c net.Conn, emit func(traplog.Event)) {
		r := bufio.NewScanner(c)
		for r.Scan() {
			user, pw, _ := strings.Cut(r.Text(), " ")
			s.Login(emit, user, "password", pw)
			_, _ = io.WriteString(c, "530 denied\r\n")
		}
	}
	addr, ev := serve(t, s)
	c := dial(t, addr)
	r := bufio.NewReader(c)
	if l, _ := r.ReadString('\n'); l != "220 ready\r\n" {
		t.Fatalf("banner = %q", l)
	}
	for _, line := range []string{"alice guess\n", "bob planted-pw\n"} {
		_, _ = io.WriteString(c, line)
		if l, _ := r.ReadString('\n'); l != "530 denied\r\n" {
			t.Fatalf("reply = %q", l)
		}
	}
	got := ev.wait(t, 3)
	if got[0].Kind != traplog.Connect {
		t.Errorf("first = %+v", got[0])
	}
	if e := got[1]; e.Kind != traplog.Auth || e.Username != "alice" || e.Auth != "password" || e.TokenID != "" || e.Protocol != "test" {
		t.Errorf("guess = %+v", e)
	}
	if e := got[2]; e.Kind != traplog.Use || e.Username != "bob" || e.TokenID != "creds" {
		t.Errorf("planted = %+v", e)
	}
}

func TestGenericWithoutHandlerHoldsUntilStop(t *testing.T) {
	s := &Service{Source: "network/test", Mode: "generic", Banner: "hello\n"}
	addr, _ := serve(t, s)
	c := dial(t, addr)
	if l, _ := bufio.NewReader(c).ReadString('\n'); l != "hello\n" {
		t.Fatalf("banner = %q", l)
	}
	done := make(chan error, 1)
	go func() { done <- s.Stop(context.Background()) }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Stop hangs on an open connection")
	}
}

func TestFaithfulRunsHandler(t *testing.T) {
	s := &Service{Source: "network/test", Mode: "faithful", Banner: "not sent\n",
		Faithful: func(c net.Conn, emit func(traplog.Event)) {
			emit(traplog.Event{Kind: traplog.Command, Command: "id"})
			_, _ = io.WriteString(c, "uid=0\n")
		}}
	addr, ev := serve(t, s)
	if b, _ := io.ReadAll(dial(t, addr)); string(b) != "uid=0\n" {
		t.Errorf("faithful wrote %q", b)
	}
	if e := ev.wait(t, 2)[1]; e.Kind != traplog.Command || e.Command != "id" || e.Mode != "faithful" {
		t.Errorf("event = %+v", e)
	}
}

func TestServeRejectsBadMode(t *testing.T) {
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	defer ln.Close()
	for _, s := range []*Service{{Mode: "bogus"}, {Mode: "faithful"}} {
		if s.Serve(ln, func(traplog.Event) {}) == nil {
			t.Errorf("mode %q without handler accepted", s.Mode)
		}
	}
}
