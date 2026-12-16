// Package rdp is the RDP network layer on port 3389. It answers the X.224
// Connection Request with a Connection Confirm that selects NLA (CredSSP
// over TLS), runs the NTLM exchange of CredSSP and denies the login with
// STATUS_LOGON_FAILURE. The user name is logged twice when the client sends
// both: the mstshash cookie of the Connection Request (an auth event) and
// the DOMAIN\user of the NTLM login (a use event when its NTLMv2 response
// was computed from a planted rdp password, auth otherwise). Depending on
// the network realism of its group,
//
//	refused   accepts TCP connections, logs them and resets them at once
//	generic   a Windows Server 2019 host that requires NLA; every login
//	          fails, a client that does not offer NLA is told
//	          HYBRID_REQUIRED_BY_SERVER
//
//	faithful  accepts the bound login (or, unbound, any planted one) and
//	          hands the session to xrdp, which has no desktop to open for
//	          the account (see xrdp.go)
package rdp

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/big"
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
var Kind = assemble.NetworkKind(config.NetworkServiceTypeRDP)

// Port is the RDP port.
const Port = 3389

// requested and selected protocols of RDP_NEG_REQ / RDP_NEG_RSP
const (
	protoSSL    = 1
	protoHybrid = 2 // CredSSP (NLA)

	hybridRequired = 5 // RDP_NEG_FAILURE code HYBRID_REQUIRED_BY_SERVER
	logonFailure   = 0xC000006D
	maxMessage     = 1 << 16
)

// Layer is one RDP host.
type Layer struct {
	spec assemble.LayerSpec

	// set by Build
	mode     string
	keys     map[string]string // planted rdp password -> token id
	users    map[string]string // token id -> its login
	domain   string            // NetBIOS domain, e.g. ACME or WORKGROUP
	computer string            // NetBIOS computer name, e.g. TS02
	tls      *tls.Config

	svc network.Service

	backend string // faithful: address of the xrdp server
	xrdp    *exec.Cmd
}

// New is the factory constructor.
func New(spec assemble.LayerSpec) (master.Layer, error) { return &Layer{spec: spec}, nil }

func (l *Layer) Kind() string { return Kind }

// Build collects the planted rdp passwords, names the host (in the bound
// token's domain) and makes its self-signed certificate, as Windows does.
func (l *Layer) Build(_ context.Context, in facts.Facts) (facts.Facts, error) {
	l.mode = in[master.RealismKey]
	switch config.NetworkRealismLevel(l.mode) {
	case config.NetworkRealismLevelRefused, config.NetworkRealismLevelGeneric, config.NetworkRealismLevelFaithful:
	default:
		return nil, fmt.Errorf("unknown network realism %q", l.mode)
	}
	seed, err := strconv.ParseUint(in[facts.RunSeed], 10, 64)
	if err != nil {
		return nil, fmt.Errorf("fact %s: %w", facts.RunSeed, err)
	}
	l.domain = "WORKGROUP"
	if b := l.spec.Bind; b != "" {
		if t := in[facts.TokenKey(b, facts.TokenType)]; t != string(config.TokenTypeRDPCredentials) {
			return nil, fmt.Errorf("bound token %q is %q, not %s", b, t, config.TokenTypeRDPCredentials)
		}
		if d := in[facts.TokenKey(b, facts.TokenRDPDomain)]; d != "" {
			l.domain = strings.ToUpper(d)
		}
	}
	l.keys, l.users = map[string]string{}, map[string]string{}
	for k, v := range in {
		rest, ok := strings.CutPrefix(k, "token.")
		id, isPw := strings.CutSuffix(rest, "."+facts.TokenRDPPassword)
		if ok && isPw && v != "" {
			l.keys[v] = id
			l.users[id] = in[facts.TokenKey(id, facts.TokenRDPUser)]
		}
	}
	r := helpers.NewRand(helpers.Salt(seed, "rdp/"+l.spec.ID))
	l.computer = fmt.Sprintf("TS%02d", 1+r.IntN(3))
	name := strings.ToLower(l.computer)
	if l.domain != "WORKGROUP" {
		name += "." + strings.ToLower(l.domain) + ".local"
	}
	cert, err := selfSigned(name, helpers.Ago(r, time.Now(), 10, 150))
	if err != nil {
		return nil, err
	}
	l.tls = &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS10, MaxVersion: tls.VersionTLS12}
	return facts.Facts{facts.NetKey(l.spec.ID, facts.NetMode): l.mode}, nil
}

// selfSigned is the certificate Remote Desktop makes for itself: RSA 2048,
// CN the host's DNS name, valid six months.
func selfSigned(cn string, from time.Time) (tls.Certificate, error) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return tls.Certificate{}, err
	}
	sn, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 127))
	if err != nil {
		return tls.Certificate{}, err
	}
	tmpl := &x509.Certificate{
		SerialNumber: sn,
		Subject:      pkix.Name{CommonName: cn},
		NotBefore:    from,
		NotAfter:     from.AddDate(0, 6, 0),
		KeyUsage:     x509.KeyUsageKeyEncipherment | x509.KeyUsageDataEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, err
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, nil
}

// Start serves port 3389.
func (l *Layer) Start(ctx context.Context, rt master.Runtime, emit func(traplog.Event)) error {
	lr, ok := rt.(network.PortListener)
	if !ok {
		return errors.New("runtime cannot provide a tcp port for the rdp service")
	}
	ln, err := lr.ListenTCP(ctx, l.spec.ID, Port)
	if err != nil {
		return err
	}
	l.svc = network.Service{Source: Kind, Protocol: "rdp", Mode: l.mode, Keys: l.keys, Generic: l.serve, Faithful: l.serve}
	if l.faithful() && l.backend == "" {
		if err := l.startXrdp(); err != nil {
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
	if l.xrdp != nil {
		_ = l.xrdp.Process.Kill()
		_ = l.xrdp.Wait()
	}
	return l.svc.Stop(ctx)
}

// serve answers one connection: Connection Request, then NLA.
func (l *Layer) serve(c net.Conn, emit func(traplog.Event)) {
	pdu, err := readTPKT(c)
	// X.224 Connection Request: LI, CR code, dst-ref, src-ref, class
	if err != nil || len(pdu) < 7 || pdu[1]&0xF0 != 0xE0 {
		return
	}
	v := pdu[7:min(len(pdu), 1+int(pdu[0]))]
	if rest, ok := bytes.CutPrefix(v, []byte("Cookie: mstshash=")); ok {
		user, after, _ := bytes.Cut(rest, []byte("\r\n"))
		l.svc.Login(emit, string(user), "mstshash", "")
		v = after
	} else if i := bytes.Index(v, []byte("\r\n")); i >= 0 && bytes.HasPrefix(v, []byte("Cookie: ")) {
		v = v[i+2:] // a load balancer routing token
	}
	if len(v) < 8 || v[0] != 1 {
		return // standard RDP security only: an NLA host hangs up
	}
	if binary.LittleEndian.Uint32(v[4:])&protoHybrid == 0 {
		_ = writeTPKT(c, confirm(3, hybridRequired))
		return
	}
	if writeTPKT(c, confirm(2, protoHybrid)) != nil {
		return
	}
	tc := tls.Server(c, l.tls)
	if tc.Handshake() != nil {
		return
	}
	if l.nla(tc, emit) {
		l.relay(tc)
	}
}

func (l *Layer) faithful() bool { return l.mode == string(config.NetworkRealismLevelFaithful) }

// accepts reports whether faithful mode lets user in with planted token id.
func (l *Layer) accepts(user, id string) bool {
	return l.faithful() && id != "" && (l.spec.Bind == "" || id == l.spec.Bind) && strings.EqualFold(user, l.users[id])
}

// confirm is an X.224 Connection Confirm carrying an RDP_NEG_RSP (typ 2:
// value is the selected protocol) or an RDP_NEG_FAILURE (typ 3: the code).
func confirm(typ byte, value uint32) []byte {
	flags := byte(0)
	if typ == 2 {
		flags = 0x1f // extended client data, gfx, restricted admin, redirected auth
	}
	b := []byte{14, 0xd0, 0, 0, 0x12, 0x34, 0, typ, flags, 8, 0}
	return binary.LittleEndian.AppendUint32(b, value)
}

// tsRequest is the CredSSP message (MS-CSSP 2.2.1).
type tsRequest struct {
	Version     int         `asn1:"explicit,tag:0"`
	NegoTokens  []negoToken `asn1:"optional,explicit,tag:1"`
	AuthInfo    []byte      `asn1:"optional,explicit,tag:2"`
	PubKeyAuth  []byte      `asn1:"optional,explicit,tag:3"`
	ErrorCode   int         `asn1:"optional,explicit,tag:4,default:0"`
	ClientNonce []byte      `asn1:"optional,explicit,tag:5"`
}

type negoToken struct {
	Token []byte `asn1:"explicit,tag:0"`
}

// nla runs CredSSP: NTLM NEGOTIATE, CHALLENGE, AUTHENTICATE, then the
// failure, or the key exchange of an accepted login. It reports whether the
// client is in.
func (l *Layer) nla(c net.Conn, emit func(traplog.Event)) bool {
	req, err := readTSRequest(c)
	if err != nil || len(req.NegoTokens) == 0 || ntlm.Type(req.NegoTokens[0].Token) != 1 {
		return false
	}
	version := min(req.Version, 6)
	var challenge [8]byte
	_, _ = rand.Read(challenge[:])
	if writeTSRequest(c, tsRequest{Version: version,
		NegoTokens: []negoToken{{ntlm.Challenge(l.domain, l.computer, challenge)}}}) != nil {
		return false
	}
	req, err = readTSRequest(c)
	if err != nil {
		return false
	}
	if len(req.NegoTokens) == 0 || ntlm.Type(req.NegoTokens[0].Token) != 3 {
		emit(traplog.Event{Kind: traplog.Auth, Auth: "unknown"})
		return false
	}
	lg := ntlm.Authenticated(req.NegoTokens[0].Token)
	pw := lg.Planted(l.keys, challenge)
	if id := l.svc.Login(emit, lg.Name(), lg.Method, pw); l.accepts(lg.User, id) {
		return l.welcome(c, req, pw, version)
	}
	if version >= 3 { // older CredSSP has no errorCode: the client sees the hang-up
		status := uint32(logonFailure)
		_ = writeTSRequest(c, tsRequest{Version: version, ErrorCode: int(int32(status))}) // an NTSTATUS, signed on the wire
	}
	return false
}

// welcome proves the server's key to the client (MS-CSSP 3.1.5) and takes the
// credentials it then delegates, which are dropped: the login is logged already.
func (l *Layer) welcome(c net.Conn, req tsRequest, password string, version int) bool {
	s, err := ntlm.NewSession(req.NegoTokens[0].Token, password)
	if err != nil {
		return false
	}
	if _, err := s.Open(req.PubKeyAuth); err != nil {
		return false
	}
	key := x509.MarshalPKCS1PublicKey(&l.tls.Certificates[0].PrivateKey.(*rsa.PrivateKey).PublicKey)
	if version >= 5 {
		h := sha256.New()
		h.Write([]byte("CredSSP Server-To-Client Binding Hash\x00"))
		h.Write(req.ClientNonce)
		h.Write(key)
		key = h.Sum(nil)
	} else {
		key[0]++
	}
	if writeTSRequest(c, tsRequest{Version: version, PubKeyAuth: s.Seal(key)}) != nil {
		return false
	}
	req, err = readTSRequest(c)
	return err == nil && len(req.AuthInfo) > 0
}

func readTSRequest(r io.Reader) (tsRequest, error) {
	var req tsRequest
	b, err := readDER(r)
	if err == nil {
		_, err = asn1.Unmarshal(b, &req)
	}
	return req, err
}

func writeTSRequest(w io.Writer, req tsRequest) error {
	b, err := asn1.Marshal(req)
	if err == nil {
		_, err = w.Write(b)
	}
	return err
}

// readDER reads one DER element (a CredSSP message has no other framing).
func readDER(r io.Reader) ([]byte, error) {
	h := make([]byte, 2, 6)
	if _, err := io.ReadFull(r, h); err != nil {
		return nil, err
	}
	n := int(h[1])
	if n&0x80 != 0 {
		k := n & 0x7f
		if k == 0 || k > 3 {
			return nil, fmt.Errorf("der length of %d bytes", k)
		}
		h = h[:2+k]
		if _, err := io.ReadFull(r, h[2:]); err != nil {
			return nil, err
		}
		n = 0
		for _, b := range h[2:] {
			n = n<<8 | int(b)
		}
	}
	if n > maxMessage {
		return nil, fmt.Errorf("message of %d bytes", n)
	}
	b := make([]byte, len(h)+n)
	copy(b, h)
	_, err := io.ReadFull(r, b[len(h):])
	return b, err
}

// readTPKT reads one TPKT packet (RFC 1006) and returns its payload.
func readTPKT(r io.Reader) ([]byte, error) {
	var h [4]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		return nil, err
	}
	n := int(binary.BigEndian.Uint16(h[2:]))
	if h[0] != 3 || n < 4 {
		return nil, errors.New("not a TPKT packet")
	}
	b := make([]byte, n-4)
	_, err := io.ReadFull(r, b)
	return b, err
}

func writeTPKT(w io.Writer, b []byte) error {
	_, err := w.Write(append([]byte{3, 0, byte((len(b) + 4) >> 8), byte(len(b) + 4)}, b...))
	return err
}
