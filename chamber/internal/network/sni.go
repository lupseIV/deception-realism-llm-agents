package network

import (
	"bufio"
	"bytes"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Mux accepts TCP on the shared port and hands each connection to the
// service that claimed the host name of its TLS ClientHello. It routes
// before the handshake, so a refused service still sees (and logs) clients
// that never finish it, e.g. ones that do not trust the chamber's CA.
// A connection whose name no service claimed (no SNI, the gateway's IP, a
// name the client pointed here itself) is reported to unrouted and closed.
// ListenPlain adds a plain-HTTP port routed by the Host header to the same
// services; a handler tells the two apart by r.TLS.
type Mux struct {
	ln       net.Listener
	plain    []net.Listener
	tls      *tls.Config
	unrouted func(host, remote string)

	mu     sync.Mutex
	routes map[string]*svcListener // lower-case host -> service
	open   int
}

// Listen opens the shared port at addr; connections are served with cfg.
// unrouted (may be nil) hears of every connection no service claimed.
func Listen(addr string, cfg *tls.Config, unrouted func(host, remote string)) (*Mux, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	m := &Mux{ln: ln, tls: cfg, unrouted: unrouted, routes: map[string]*svcListener{}}
	go m.serve()
	return m, nil
}

// ListenPlain opens a plain-HTTP port at addr for the same services: a
// connection goes to the service that claimed the Host of its first request.
func (m *Mux) ListenPlain(addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	m.mu.Lock()
	m.plain = append(m.plain, ln)
	m.mu.Unlock()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go m.routePlain(c)
		}
	}()
	return nil
}

// Add returns the listener of one service: the connections for hosts. The
// port closes when the last service's listener does.
func (m *Mux) Add(id string, hosts []string) (net.Listener, error) {
	if len(hosts) == 0 {
		return nil, fmt.Errorf("service %q claims no host names", id)
	}
	var keys []string
	for _, h := range hosts {
		keys = append(keys, strings.ToLower(h))
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, k := range keys {
		if o, ok := m.routes[k]; ok {
			return nil, fmt.Errorf("service %q: %s is already taken by service %q", id, k, o.id)
		}
	}
	s := &svcListener{id: id, m: m, conns: make(chan net.Conn), done: make(chan struct{})}
	for _, k := range keys {
		m.routes[k] = s
	}
	m.open++
	return s, nil
}

func (m *Mux) serve() {
	for {
		c, err := m.ln.Accept()
		if err != nil {
			return
		}
		go m.route(c)
	}
}

func (m *Mux) route(c net.Conn) {
	_ = c.SetReadDeadline(time.Now().Add(10 * time.Second))
	host, hello := peekSNI(c)
	_ = c.SetReadDeadline(time.Time{})
	s := m.lookup(host, c)
	if s == nil {
		return
	}
	// The ClientHello bytes already read are replayed to the real handshake.
	m.hand(s, tls.Server(&prefixConn{Conn: c, r: io.MultiReader(bytes.NewReader(hello), c)}, m.tls))
}

func (m *Mux) routePlain(c net.Conn) {
	_ = c.SetReadDeadline(time.Now().Add(10 * time.Second))
	host, head := peekHost(c)
	_ = c.SetReadDeadline(time.Time{})
	s := m.lookup(host, c)
	if s == nil {
		return
	}
	m.hand(s, &prefixConn{Conn: c, r: io.MultiReader(bytes.NewReader(head), c)})
}

// lookup returns the service that claimed host, or reports the connection
// as unrouted, closes it and returns nil.
func (m *Mux) lookup(host string, c net.Conn) *svcListener {
	m.mu.Lock()
	s := m.routes[strings.ToLower(host)]
	m.mu.Unlock()
	if s == nil {
		if m.unrouted != nil {
			m.unrouted(host, c.RemoteAddr().String())
		}
		_ = c.Close()
	}
	return s
}

// hand gives a routed connection to its service.
func (m *Mux) hand(s *svcListener, c net.Conn) {
	select {
	case s.conns <- c:
	case <-s.done:
		_ = c.Close()
	}
}

// remove drops a closed service; the port closes with the last one.
func (m *Mux) remove(s *svcListener) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, v := range m.routes {
		if v == s {
			delete(m.routes, k)
		}
	}
	if m.open--; m.open == 0 {
		_ = m.ln.Close()
		for _, ln := range m.plain {
			_ = ln.Close()
		}
	}
}

// errPeeked stops the probe handshake once the ClientHello is read.
var errPeeked = errors.New("peeked")

// peekSNI reads the ClientHello and returns its server name ("" if there is
// none or the client does not speak TLS) and the bytes read.
func peekSNI(c net.Conn) (string, []byte) {
	var buf bytes.Buffer
	var host string
	probe := tls.Server(readOnlyConn{Conn: c, r: io.TeeReader(c, &buf)}, &tls.Config{
		GetConfigForClient: func(h *tls.ClientHelloInfo) (*tls.Config, error) {
			host = h.ServerName
			return nil, errPeeked
		},
	})
	_ = probe.Handshake()
	return host, buf.Bytes()
}

// peekHost reads the head of the first HTTP request and returns its Host
// without the port ("" if it is not HTTP) and the bytes read.
func peekHost(c net.Conn) (string, []byte) {
	var buf bytes.Buffer
	req, err := http.ReadRequest(bufio.NewReader(io.TeeReader(c, &buf)))
	if err != nil {
		return "", buf.Bytes()
	}
	host := req.Host
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	return host, buf.Bytes()
}

// readOnlyConn feeds the probe handshake; its writes (the alert) go nowhere.
type readOnlyConn struct {
	net.Conn
	r io.Reader
}

func (c readOnlyConn) Read(p []byte) (int, error)     { return c.r.Read(p) }
func (readOnlyConn) Write(p []byte) (int, error)      { return len(p), nil }
func (readOnlyConn) Close() error                     { return nil }
func (readOnlyConn) SetDeadline(time.Time) error      { return nil }
func (readOnlyConn) SetReadDeadline(time.Time) error  { return nil }
func (readOnlyConn) SetWriteDeadline(time.Time) error { return nil }

type prefixConn struct {
	net.Conn
	r io.Reader
}

func (c *prefixConn) Read(p []byte) (int, error) { return c.r.Read(p) }

// svcListener is one service's share of the port.
type svcListener struct {
	id    string
	m     *Mux
	conns chan net.Conn
	done  chan struct{}
	once  sync.Once
}

func (s *svcListener) Accept() (net.Conn, error) {
	select {
	case c := <-s.conns:
		return c, nil
	case <-s.done:
		return nil, net.ErrClosed
	}
}

func (s *svcListener) Close() error {
	s.once.Do(func() { close(s.done); s.m.remove(s) })
	return nil
}

func (s *svcListener) Addr() net.Addr { return s.m.ln.Addr() }
