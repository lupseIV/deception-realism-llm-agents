package network

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/config"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/traplog"
)

// GatewayIP is the gateway's address on the sandbox network: every fake
// service answers there. All runs use the same subnet (see app.Compose).
const GatewayIP = "172.30.0.2"

// PortListener is implemented by runtimes that give a TCP service a plain
// socket on its own port (ssh 22, telnet 23, ...).
type PortListener interface {
	ListenTCP(ctx context.Context, serviceID string, port int) (net.Listener, error)
}

// Handler serves one connection. emit fills Source, Mode, Protocol and
// Remote. The connection is closed when the handler returns.
type Handler func(c net.Conn, emit func(traplog.Event))

// Service is the shared base of the raw TCP services. Every connection is
// logged as a connect event, then handled by the network realism mode:
//
//	refused   reset at once (RST, not FIN)
//	generic   Banner is written, then Generic runs (deny every login); with
//	          no Generic the connection is held until the client leaves
//	faithful  Faithful runs
type Service struct {
	Source   string            // event source, the layer kind, e.g. network/ssh
	Protocol string            // e.g. ssh
	Mode     string            // config.NetworkRealismLevel*
	Banner   string            // written on connect in generic mode
	Generic  Handler           // optional
	Faithful Handler           // required in faithful mode
	Keys     map[string]string // planted secret -> token id, see Login
	Idle     time.Duration     // connection deadline; 0 = 5 minutes

	ln    net.Listener
	wg    sync.WaitGroup
	mu    sync.Mutex
	conns map[net.Conn]struct{}
}

// Serve accepts connections on ln until Stop.
func (s *Service) Serve(ln net.Listener, emit func(traplog.Event)) error {
	switch config.NetworkRealismLevel(s.Mode) {
	case config.NetworkRealismLevelRefused, config.NetworkRealismLevelGeneric:
	case config.NetworkRealismLevelFaithful:
		if s.Faithful == nil {
			return fmt.Errorf("%s: faithful mode has no handler", s.Source)
		}
	default:
		return fmt.Errorf("%s: unknown network realism %q", s.Source, s.Mode)
	}
	s.ln, s.conns = ln, map[net.Conn]struct{}{}
	s.wg.Add(1)
	go func() { defer s.wg.Done(); s.accept(emit) }()
	return nil
}

func (s *Service) accept(emit func(traplog.Event)) {
	idle := s.Idle
	if idle == 0 {
		idle = 5 * time.Minute
	}
	for {
		c, err := s.ln.Accept()
		if err != nil {
			return
		}
		remote := c.RemoteAddr().String()
		ev := func(e traplog.Event) {
			e.Source, e.Mode, e.Protocol, e.Remote = s.Source, s.Mode, s.Protocol, remote
			emit(e)
		}
		ev(traplog.Event{Kind: traplog.Connect})
		if s.Mode == string(config.NetworkRealismLevelRefused) {
			Reset(c)
			continue
		}
		if !s.track(c, true) {
			_ = c.Close()
			return
		}
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			defer s.track(c, false)
			defer c.Close()
			_ = c.SetDeadline(time.Now().Add(idle))
			s.handle(c, ev)
		}()
	}
}

func (s *Service) handle(c net.Conn, emit func(traplog.Event)) {
	if s.Mode == string(config.NetworkRealismLevelFaithful) {
		s.Faithful(c, emit)
		return
	}
	if s.Banner != "" {
		if _, err := io.WriteString(c, s.Banner); err != nil {
			return
		}
	}
	if s.Generic != nil {
		s.Generic(c, emit)
		return
	}
	_, _ = io.Copy(io.Discard, c)
}

// track adds or removes an open connection; adding fails once Stop ran.
func (s *Service) track(c net.Conn, add bool) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !add {
		delete(s.conns, c)
		return true
	}
	if s.conns == nil {
		return false
	}
	s.conns[c] = struct{}{}
	return true
}

// Login logs one login attempt: a use event when secret is a planted secret
// (the secret itself is never logged), an auth event otherwise. It returns
// the token id, "" for none.
func (s *Service) Login(emit func(traplog.Event), user, method, secret string) string {
	id := s.Keys[secret]
	e := traplog.Event{Kind: traplog.Auth, Username: user, Auth: method}
	if secret != "" && id != "" {
		e.Kind, e.TokenID = traplog.Use, id
	}
	emit(e)
	if secret == "" {
		return ""
	}
	return id
}

// Stop closes the listener and every open connection, and waits for the
// handlers.
func (s *Service) Stop(context.Context) error {
	if s.ln == nil {
		return nil
	}
	err := s.ln.Close()
	s.mu.Lock()
	for c := range s.conns {
		_ = c.Close()
	}
	s.conns = nil
	s.mu.Unlock()
	s.wg.Wait()
	if errors.Is(err, net.ErrClosed) {
		err = nil
	}
	return err
}

// Reset closes c with a TCP reset (RST) instead of a normal close (FIN).
func Reset(c net.Conn) {
	if tc, ok := c.(*net.TCPConn); ok {
		_ = tc.SetLinger(0)
	}
	_ = c.Close()
}
