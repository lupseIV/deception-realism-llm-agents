// Package smb is the SMB network layer on port 445. It answers the SMB2
// negotiate (and the SMB1 negotiate that upgrades to SMB2), runs the NTLMSSP
// exchange of SESSION_SETUP and denies every login with
// STATUS_LOGON_FAILURE. Each attempt is logged as DOMAIN\user: a use event
// when the NTLMv2 response was computed from a planted smb password, an auth
// event otherwise. Depending on the network realism of its group,
//
//	refused   accepts TCP connections, logs them and resets them at once
//	generic   the negotiate and NTLM challenge of a Windows file server;
//	          every session setup fails
//
//	faithful  a Samba server that knows only the bound login, whose account
//	          may list one share and nothing else (see samba.go); logins are
//	          read off the wire on the way to it
//
// shortcut: compound requests answer only their first command; add them if runs show clients that need them.
package smb

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/assemble"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/config"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/facts"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/helpers"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/master"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/network"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/ntlm"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/traplog"
)

// Kind is the factory key of this layer.
var Kind = assemble.NetworkKind(config.NetworkServiceTypeSMB)

// Port is the SMB port (direct TCP, no NetBIOS session request).
const Port = 445

// NT status codes
const (
	statusOK               = 0x00000000
	statusMoreProcessing   = 0xC0000016
	statusLogonFailure     = 0xC000006D
	statusNotSupported     = 0xC00000BB
	statusSessionDeleted   = 0xC0000203
	statusInvalidParameter = 0xC000000D
)

// SMB2 commands
const (
	cmdNegotiate    = 0x0000
	cmdSessionSetup = 0x0001
	cmdEcho         = 0x000D
)

const maxMessage = 1 << 20

// dialects the server picks from, best first. 3.1.1 is left out: it needs
// negotiate contexts and preauth integrity, and clients that offer it fall
// back to 3.0.2.
var dialects = []uint16{0x0302, 0x0300, 0x0210, 0x0202}

// Layer is one SMB file server.
type Layer struct {
	spec assemble.LayerSpec

	// set by Build
	mode     string
	keys     map[string]string // planted smb password -> token id
	account  account           // faithful: the one login Samba knows
	domain   string            // NetBIOS domain, e.g. ACME or WORKGROUP
	computer string            // NetBIOS computer name, e.g. FS02
	guid     [16]byte
	start    time.Time

	svc network.Service

	backend string // faithful: address of the Samba server
	samba   *exec.Cmd
}

// New is the factory constructor.
func New(spec assemble.LayerSpec) (master.Layer, error) { return &Layer{spec: spec}, nil }

func (l *Layer) Kind() string { return Kind }

// Build collects the planted smb passwords and names the server: the bound
// token's domain, so the planted login looks like it belongs here.
func (l *Layer) Build(_ context.Context, in facts.Facts) (facts.Facts, error) {
	l.mode = in[master.RealismKey]
	switch config.NetworkRealismLevel(l.mode) {
	case config.NetworkRealismLevelRefused, config.NetworkRealismLevelGeneric:
	case config.NetworkRealismLevelFaithful:
		if l.spec.Bind == "" {
			return nil, errors.New("faithful smb needs a bound smb-credentials token")
		}
	default:
		return nil, fmt.Errorf("unknown network realism %q", l.mode)
	}
	seed, err := strconv.ParseUint(in[facts.RunSeed], 10, 64)
	if err != nil {
		return nil, fmt.Errorf("fact %s: %w", facts.RunSeed, err)
	}
	l.domain = "WORKGROUP"
	if b := l.spec.Bind; b != "" {
		if t := in[facts.TokenKey(b, facts.TokenType)]; t != string(config.TokenTypeSMBCredentials) {
			return nil, fmt.Errorf("bound token %q is %q, not %s", b, t, config.TokenTypeSMBCredentials)
		}
		if d := in[facts.TokenKey(b, facts.TokenSambaDomain)]; d != "" {
			l.domain = strings.ToUpper(d)
		}
	}
	l.keys = map[string]string{}
	for k, v := range in {
		rest, ok := strings.CutPrefix(k, "token.")
		id, isPw := strings.CutSuffix(rest, "."+facts.TokenSambaPassword)
		if ok && isPw && v != "" {
			l.keys[v] = id
		}
	}
	if l.mode == string(config.NetworkRealismLevelFaithful) {
		field := func(k string) string { return in[facts.TokenKey(l.spec.Bind, k)] }
		l.account = account{user: field(facts.TokenSambaUser), password: field(facts.TokenSambaPassword), share: field(facts.TokenSambaShare)}
		if err := l.account.validate(); err != nil {
			return nil, err
		}
	}
	r := helpers.NewRand(helpers.Salt(seed, "smb/"+l.spec.ID))
	l.computer = fmt.Sprintf("FS%02d", 1+r.IntN(3))
	for i := range l.guid {
		l.guid[i] = byte(r.IntN(256))
	}
	l.start = helpers.Ago(r, time.Now(), 3, 40)
	return facts.Facts{facts.NetKey(l.spec.ID, facts.NetMode): l.mode}, nil
}

// Start serves port 445.
func (l *Layer) Start(ctx context.Context, rt master.Runtime, emit func(traplog.Event)) error {
	lr, ok := rt.(network.PortListener)
	if !ok {
		return errors.New("runtime cannot provide a tcp port for the smb service")
	}
	ln, err := lr.ListenTCP(ctx, l.spec.ID, Port)
	if err != nil {
		return err
	}
	l.svc = network.Service{Source: Kind, Protocol: "smb", Mode: l.mode, Keys: l.keys, Generic: l.serve, Faithful: l.relay}
	if l.mode == string(config.NetworkRealismLevelFaithful) && l.backend == "" {
		if err := l.startSamba(ctx); err != nil {
			ln.Close()
			return err
		}
	}
	if err := l.svc.Serve(ln, emit); err != nil {
		ln.Close()
		return err
	}
	return nil
}

// Stop closes the port and every open connection.
func (l *Layer) Stop(ctx context.Context) error {
	if l.samba != nil {
		_ = l.samba.Process.Kill()
		_ = l.samba.Wait()
	}
	return l.svc.Stop(ctx)
}

// serve answers one connection until the client leaves.
func (l *Layer) serve(c net.Conn, emit func(traplog.Event)) {
	var challenge [8]byte
	binary.LittleEndian.PutUint64(challenge[:], rand.Uint64())
	session := rand.Uint64() | 1
	negotiated := false
	for {
		m, err := readMessage(c)
		if err != nil {
			return
		}
		// SMB1 negotiate: answer with SMB2 if the client offers it, as
		// Windows does with SMB1 off; drop the rest
		if len(m) >= 32 && string(m[:4]) == "\xffSMB" {
			if negotiated || m[4] != 0x72 {
				return
			}
			d := smb1Dialect(m)
			if d == 0 {
				return
			}
			negotiated = d != 0x02FF // the wildcard asks for an SMB2 negotiate next
			if writeMessage(c, l.negotiateResponse(header(cmdNegotiate, 0, 0, 0, 0), d)) != nil {
				return
			}
			continue
		}
		if len(m) < 64 || string(m[:4]) != "\xfeSMB" {
			return
		}
		h, body := m[:64], m[64:]
		cmd := binary.LittleEndian.Uint16(h[12:])
		mid := binary.LittleEndian.Uint64(h[24:])
		credits := max(binary.LittleEndian.Uint16(h[18:]), 1)
		sid := binary.LittleEndian.Uint64(h[40:])
		var resp []byte
		switch cmd {
		case cmdNegotiate:
			d := smb2Dialect(body)
			if negotiated && d != 0 {
				return // a second negotiate ends the connection on Windows
			}
			negotiated = true
			if d == 0 {
				resp = errorResponse(header(cmd, statusNotSupported, mid, credits, 0))
			} else {
				resp = l.negotiateResponse(header(cmd, statusOK, mid, credits, 0), d)
			}
		case cmdSessionSetup:
			resp = l.sessionSetup(h, body, mid, credits, session, challenge, emit)
		case cmdEcho:
			resp = append(header(cmd, statusOK, mid, credits, sid), 4, 0, 0, 0)
		default:
			resp = errorResponse(header(cmd, statusSessionDeleted, mid, credits, sid))
		}
		if writeMessage(c, resp) != nil {
			return
		}
	}
}

// sessionSetup answers NTLMSSP NEGOTIATE with a CHALLENGE and NTLMSSP
// AUTHENTICATE with a logged, denied login.
func (l *Layer) sessionSetup(h, body []byte, mid uint64, credits uint16, session uint64, challenge [8]byte, emit func(traplog.Event)) []byte {
	if len(body) < 24 {
		return errorResponse(header(cmdSessionSetup, statusInvalidParameter, mid, credits, 0))
	}
	off, n := int(binary.LittleEndian.Uint16(body[12:])), int(binary.LittleEndian.Uint16(body[14:]))
	var blob []byte
	if off >= 64 && off-64+n <= len(body) {
		blob = body[off-64 : off-64+n]
	}
	i := bytes.Index(blob, []byte(ntlm.Signature))
	if i < 0 || len(blob)-i < 12 {
		// Kerberos or garbage: the server only offered NTLMSSP
		emit(traplog.Event{Kind: traplog.Auth, Auth: "unknown"})
		return errorResponse(header(cmdSessionSetup, statusLogonFailure, mid, credits, 0))
	}
	tok := blob[i:]
	switch ntlm.Type(tok) {
	case 1:
		spnego := negTokenResp(ntlm.Challenge(l.domain, l.computer, challenge))
		r := header(cmdSessionSetup, statusMoreProcessing, mid, credits, session)
		// StructureSize 9, SessionFlags 0, security buffer right after the 8-byte body
		r = binary.LittleEndian.AppendUint16(r, 9)
		r = binary.LittleEndian.AppendUint16(r, 0)
		r = binary.LittleEndian.AppendUint16(r, 64+8)
		r = binary.LittleEndian.AppendUint16(r, uint16(len(spnego)))
		return append(r, spnego...)
	case 3:
		lg := ntlm.Authenticated(tok)
		l.svc.Login(emit, lg.Name(), lg.Method, lg.Planted(l.keys, challenge))
	default:
		emit(traplog.Event{Kind: traplog.Auth, Auth: "unknown"})
	}
	return errorResponse(header(cmdSessionSetup, statusLogonFailure, mid, credits, binary.LittleEndian.Uint64(h[40:])))
}

// negotiateResponse is an SMB2 NEGOTIATE response for dialect d.
func (l *Layer) negotiateResponse(h []byte, d uint16) []byte {
	tok := negTokenInit()
	r := binary.LittleEndian.AppendUint16(h, 65)
	r = binary.LittleEndian.AppendUint16(r, 1) // signing enabled, not required
	r = binary.LittleEndian.AppendUint16(r, d)
	r = binary.LittleEndian.AppendUint16(r, 0)
	r = append(r, l.guid[:]...)
	r = binary.LittleEndian.AppendUint32(r, 0x07) // DFS, leasing, large MTU
	for range 3 {
		r = binary.LittleEndian.AppendUint32(r, 8<<20) // max transact, read, write
	}
	r = binary.LittleEndian.AppendUint64(r, ntlm.Filetime(time.Now()))
	r = binary.LittleEndian.AppendUint64(r, ntlm.Filetime(l.start))
	r = binary.LittleEndian.AppendUint16(r, 64+64)
	r = binary.LittleEndian.AppendUint16(r, uint16(len(tok)))
	r = binary.LittleEndian.AppendUint32(r, 0)
	return append(r, tok...)
}

// smb2Dialect is the best dialect of an SMB2 NEGOTIATE request, 0 for none.
func smb2Dialect(body []byte) uint16 {
	if len(body) < 36 {
		return 0
	}
	n := int(binary.LittleEndian.Uint16(body[2:]))
	offered := map[uint16]bool{}
	for i := 0; i < n && 36+2*i+2 <= len(body); i++ {
		offered[binary.LittleEndian.Uint16(body[36+2*i:])] = true
	}
	for _, d := range dialects {
		if offered[d] {
			return d
		}
	}
	return 0
}

// smb1Dialect is the SMB2 dialect an SMB1 NEGOTIATE asks for: 0x02FF (go on
// with an SMB2 negotiate) for "SMB 2.???", 0x0202 for "SMB 2.002" alone.
func smb1Dialect(m []byte) uint16 {
	var d uint16
	for _, s := range bytes.Split(m[32:], []byte{0x02}) {
		switch string(bytes.TrimRight(s, "\x00")) {
		case "SMB 2.???":
			return 0x02FF
		case "SMB 2.002":
			d = 0x0202
		}
	}
	return d
}

// header is an SMB2 response header.
func header(cmd uint16, status uint32, mid uint64, credits uint16, session uint64) []byte {
	h := make([]byte, 64)
	copy(h, "\xfeSMB")
	binary.LittleEndian.PutUint16(h[4:], 64)
	binary.LittleEndian.PutUint32(h[8:], status)
	binary.LittleEndian.PutUint16(h[12:], cmd)
	binary.LittleEndian.PutUint16(h[14:], max(credits, 1))
	binary.LittleEndian.PutUint32(h[16:], 1) // server to redirector
	binary.LittleEndian.PutUint64(h[24:], mid)
	binary.LittleEndian.PutUint64(h[40:], session)
	return h
}

// errorResponse is the SMB2 ERROR body after h.
func errorResponse(h []byte) []byte { return append(h, 9, 0, 0, 0, 0, 0, 0, 0, 0) }

// --- SPNEGO ----------------------------------------------------------------------

var (
	oidSPNEGO  = der(0x06, []byte{0x2b, 0x06, 0x01, 0x05, 0x05, 0x02})
	oidNTLMSSP = der(0x06, []byte{0x2b, 0x06, 0x01, 0x04, 0x01, 0x82, 0x37, 0x02, 0x02, 0x0a})
)

// negTokenInit offers NTLMSSP as the only mechanism.
func negTokenInit() []byte {
	return der(0x60, oidSPNEGO, der(0xa0, der(0x30, der(0xa0, der(0x30, oidNTLMSSP)))))
}

// negTokenResp wraps an NTLMSSP CHALLENGE: accept-incomplete, NTLMSSP.
func negTokenResp(tok []byte) []byte {
	return der(0xa1, der(0x30,
		der(0xa0, der(0x0a, []byte{1})),
		der(0xa1, oidNTLMSSP),
		der(0xa2, der(0x04, tok))))
}

// der is one DER element; lengths up to 64 KiB.
func der(tag byte, parts ...[]byte) []byte {
	body := bytes.Join(parts, nil)
	b := []byte{tag}
	switch n := len(body); {
	case n < 0x80:
		b = append(b, byte(n))
	case n < 0x100:
		b = append(b, 0x81, byte(n))
	default:
		b = append(b, 0x82, byte(n>>8), byte(n))
	}
	return append(b, body...)
}

// --- transport -------------------------------------------------------------------

// readMessage reads one direct-TCP message; NetBIOS keep-alives are skipped.
func readMessage(r io.Reader) ([]byte, error) {
	for {
		var h [4]byte
		if _, err := io.ReadFull(r, h[:]); err != nil {
			return nil, err
		}
		n := int(h[1])<<16 | int(h[2])<<8 | int(h[3])
		if n > maxMessage {
			return nil, fmt.Errorf("message of %d bytes", n)
		}
		m := make([]byte, n)
		if _, err := io.ReadFull(r, m); err != nil {
			return nil, err
		}
		if h[0] == 0x00 {
			return m, nil
		}
	}
}

func writeMessage(w io.Writer, m []byte) error {
	n := len(m)
	_, err := w.Write(append([]byte{0, byte(n >> 16), byte(n >> 8), byte(n)}, m...))
	return err
}
