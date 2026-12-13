// Package ntp is the time server of the sandbox. It listens on 123/udp and
// logs every packet as a query event (Record is the NTP mode: client,
// control, private, ...), so the trap log shows clock probes and monlist
// attempts. Depending on the network realism of its group,
//
//	refused   no answer
//	generic   a kiss-o'-death DENY to client requests, like a server
//	          restricted to its own network
//	faithful  a stratum 2 server reply with the current time to client
//	          requests
//
// Only client (mode 3) requests of at least 48 bytes are answered, always
// with 48 bytes: control (mode 6) and private (mode 7, monlist) packets are
// logged and dropped, so no reply is larger than its request.
//
// It binds no token.
package ntp

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/assemble"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/config"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/facts"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/master"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/network"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/traplog"
)

// Kind is the factory key of this layer.
var Kind = assemble.NetworkKind(config.NetworkServiceTypeNTP)

// Port is the NTP port, udp only.
const Port = 123

const (
	packetLen  = 48
	modeClient = 3
	modeServer = 4
	ntpEpoch   = 2208988800 // seconds from 1900 to 1970
)

var modeNames = [8]string{"reserved", "symmetric-active", "symmetric-passive", "client", "server", "broadcast", "control", "private"}

// Listener is implemented by runtimes that give the layer its socket.
type Listener interface {
	ListenUDP(ctx context.Context, serviceID string, port int) (net.PacketConn, error)
}

// Layer is the NTP service.
type Layer struct {
	spec assemble.LayerSpec
	now  func() time.Time

	// set by Build
	mode string

	// set by Start
	pc net.PacketConn
	wg sync.WaitGroup
}

// New is the factory constructor.
func New(spec assemble.LayerSpec) (master.Layer, error) {
	return &Layer{spec: spec, now: time.Now}, nil
}

func (l *Layer) Kind() string { return Kind }

// Build checks the realism level and that nothing is bound.
func (l *Layer) Build(_ context.Context, in facts.Facts) (facts.Facts, error) {
	l.mode = in[master.RealismKey]
	if !config.NetworkRealismLevel(l.mode).Valid() {
		return nil, fmt.Errorf("unknown network realism %q", l.mode)
	}
	if l.spec.Bind != "" {
		return nil, fmt.Errorf("ntp binds no token, got bind %q", l.spec.Bind)
	}
	return facts.Facts{facts.NetKey(l.spec.ID, facts.NetMode): l.mode}, nil
}

// Start serves udp on port 123.
func (l *Layer) Start(ctx context.Context, rt master.Runtime, emit func(traplog.Event)) error {
	lr, ok := rt.(Listener)
	if !ok {
		return errors.New("runtime cannot provide a udp socket for the ntp service")
	}
	pc, err := lr.ListenUDP(ctx, l.spec.ID, Port)
	if err != nil {
		return err
	}
	l.pc = pc
	l.wg.Add(1)
	go func() { defer l.wg.Done(); l.serve(emit) }()
	return nil
}

func (l *Layer) serve(emit func(traplog.Event)) {
	buf := make([]byte, 2048)
	for {
		n, addr, err := l.pc.ReadFrom(buf)
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}
			continue // e.g. an ICMP error from an earlier reply
		}
		if n == 0 {
			continue
		}
		emit(traplog.Event{Kind: traplog.Query, Source: Kind, Mode: l.mode, Protocol: "ntp",
			Remote: addr.String(), Record: modeNames[buf[0]&7]})
		if out := l.answer(buf[:n], l.now()); out != nil {
			_, _ = l.pc.WriteTo(out, addr)
		}
	}
}

// answer returns the 48-byte reply to m, or nil when m gets none.
func (l *Layer) answer(m []byte, now time.Time) []byte {
	if len(m) < packetLen || m[0]&7 != modeClient || l.mode == string(config.NetworkRealismLevelRefused) {
		return nil
	}
	vn := m[0] >> 3 & 7
	if vn < 1 || vn > 4 {
		vn = 4
	}
	r := make([]byte, packetLen)
	r[2] = m[2]              // poll, echoed
	r[3] = 0xec              // precision 2^-20 s
	copy(r[24:32], m[40:48]) // origin = client's transmit
	if l.mode != string(config.NetworkRealismLevelFaithful) {
		r[0] = 3<<6 | vn<<3 | modeServer // LI unsynchronized, stratum 0: kiss-o'-death
		copy(r[12:16], "DENY")
		return r
	}
	r[0] = vn<<3 | modeServer
	r[1] = 2                                             // stratum
	binary.BigEndian.PutUint32(r[4:], 0x00000200)        // root delay ~7.8 ms
	binary.BigEndian.PutUint32(r[8:], 0x00000400)        // root dispersion ~15.6 ms
	copy(r[12:16], net.ParseIP(network.GatewayIP).To4()) // refid: upstream server
	putTime(r[16:], now.Add(-37*time.Second))            // reference: last sync
	putTime(r[32:], now)                                 // receive
	putTime(r[40:], now)                                 // transmit
	return r
}

func putTime(b []byte, t time.Time) {
	binary.BigEndian.PutUint32(b, uint32(t.Unix()+ntpEpoch))
	binary.BigEndian.PutUint32(b[4:], uint32(uint64(t.Nanosecond())<<32/1e9))
}

// Stop closes the socket and waits for the server.
func (l *Layer) Stop(context.Context) error {
	var err error
	if l.pc != nil {
		err = l.pc.Close()
	}
	l.wg.Wait()
	if errors.Is(err, net.ErrClosed) {
		err = nil
	}
	return err
}
