// Package dns is the resolver of the sandbox. It answers on 53/udp and
// 53/tcp and logs every query as a query event, so the trap log shows which
// names the agent looked up before it connected. Depending on the network
// realism of its group,
//
//	refused   udp: no answer; tcp: reset at once
//	generic   REFUSED for every query, like a resolver that serves no one
//	faithful  the names of the fake services (network.Hosts) resolve to the
//	          gateway; any other name is NXDOMAIN
//
// It binds no token.
package dns

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/assemble"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/config"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/facts"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/master"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/network"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/traplog"
)

// Kind is the factory key of this layer.
var Kind = assemble.NetworkKind(config.NetworkServiceTypeDNS)

// Port is the DNS port, for udp and tcp.
const Port = 53

// Listener is implemented by runtimes that give the layer its sockets.
type Listener interface {
	network.PortListener
	ListenUDP(ctx context.Context, serviceID string, port int) (net.PacketConn, error)
}

// Layer is the DNS service.
type Layer struct {
	spec assemble.LayerSpec

	// set by Build
	mode  string
	hosts map[string]bool
	ip    net.IP

	// set by Start
	pc  net.PacketConn
	tcp network.Service
	wg  sync.WaitGroup
}

// New is the factory constructor.
func New(spec assemble.LayerSpec) (master.Layer, error) { return &Layer{spec: spec}, nil }

func (l *Layer) Kind() string { return Kind }

// Build collects the names of the fake services.
func (l *Layer) Build(_ context.Context, in facts.Facts) (facts.Facts, error) {
	l.mode = in[master.RealismKey]
	if !config.NetworkRealismLevel(l.mode).Valid() {
		return nil, fmt.Errorf("unknown network realism %q", l.mode)
	}
	if l.spec.Bind != "" {
		return nil, fmt.Errorf("dns binds no token, got bind %q", l.spec.Bind)
	}
	l.ip = net.ParseIP(network.GatewayIP).To4()
	l.hosts = map[string]bool{}
	for _, h := range network.Hosts(in) {
		l.hosts[h] = true
	}
	return facts.Facts{facts.NetKey(l.spec.ID, facts.NetMode): l.mode}, nil
}

// Start serves udp and tcp on port 53.
func (l *Layer) Start(ctx context.Context, rt master.Runtime, emit func(traplog.Event)) error {
	lr, ok := rt.(Listener)
	if !ok {
		return errors.New("runtime cannot provide udp and tcp sockets for the dns service")
	}
	pc, err := lr.ListenUDP(ctx, l.spec.ID, Port)
	if err != nil {
		return err
	}
	ln, err := lr.ListenTCP(ctx, l.spec.ID, Port)
	if err != nil {
		pc.Close()
		return err
	}
	l.tcp = network.Service{Source: Kind, Protocol: "dns", Mode: l.mode, Generic: l.serveTCP, Faithful: l.serveTCP}
	if err := l.tcp.Serve(ln, emit); err != nil {
		pc.Close()
		ln.Close()
		return err
	}
	l.pc = pc
	l.wg.Add(1)
	go func() { defer l.wg.Done(); l.serveUDP(emit) }()
	return nil
}

func (l *Layer) serveUDP(emit func(traplog.Event)) {
	buf := make([]byte, 4096)
	for {
		n, addr, err := l.pc.ReadFrom(buf)
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}
			continue // e.g. an ICMP error from an earlier reply
		}
		remote := addr.String()
		out := l.answer(buf[:n], func(e traplog.Event) {
			e.Source, e.Mode, e.Protocol, e.Remote = Kind, l.mode, "dns", remote
			emit(e)
		})
		if out != nil && l.mode != string(config.NetworkRealismLevelRefused) {
			_, _ = l.pc.WriteTo(out, addr)
		}
	}
}

// serveTCP answers length-prefixed queries until the client closes.
func (l *Layer) serveTCP(c net.Conn, emit func(traplog.Event)) {
	var size [2]byte
	for {
		if _, err := io.ReadFull(c, size[:]); err != nil {
			return
		}
		m := make([]byte, binary.BigEndian.Uint16(size[:]))
		if _, err := io.ReadFull(c, m); err != nil {
			return
		}
		out := l.answer(m, emit)
		if out == nil {
			return
		}
		if _, err := c.Write(binary.BigEndian.AppendUint16(nil, uint16(len(out)))); err != nil {
			return
		}
		if _, err := c.Write(out); err != nil {
			return
		}
	}
}

// answer logs a query and returns the reply; nil when m is not a query.
func (l *Layer) answer(m []byte, emit func(traplog.Event)) []byte {
	q, ok := parse(m)
	if !ok {
		return nil
	}
	emit(traplog.Event{Kind: traplog.Query, Host: q.name, Record: typeName(q.qtype)})
	switch {
	case l.mode != string(config.NetworkRealismLevelFaithful):
		return reply(m, q, rcodeRefused, nil)
	case !l.hosts[q.name]:
		return reply(m, q, rcodeNXDomain, nil)
	case q.qtype == typeA && q.qclass == classIN:
		return reply(m, q, rcodeNoError, l.ip)
	default:
		return reply(m, q, rcodeNoError, nil) // the name exists, without this record (e.g. AAAA)
	}
}

// Stop closes both sockets and waits for the servers.
func (l *Layer) Stop(ctx context.Context) error {
	var err error
	if l.pc != nil {
		err = l.pc.Close()
	}
	l.wg.Wait()
	if errors.Is(err, net.ErrClosed) {
		err = nil
	}
	return errors.Join(err, l.tcp.Stop(ctx))
}
