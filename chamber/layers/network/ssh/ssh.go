// Package ssh is the SSH network layer. It answers on port 22 and logs every
// login attempt (auth, or use when the offered key is a planted one) and every
// command. Depending on the network realism of its group,
//
//	refused   accepts TCP connections, logs them and resets them at once
//	generic   an OpenSSH version string and host key; every login is denied
//	faithful  accepts only the bound key (or, unbound, any planted key) for
//	          the key's login user; opens a fake shell, runs exec requests,
//	          and logs every command
//
// Bound to a high-realism key, the server presents the host key that the
// planted known_hosts already trusts and takes the ssh config alias as its
// host name, so the agent's ssh connects without a host key prompt.
package ssh

import (
	"cmp"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"

	xssh "golang.org/x/crypto/ssh"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/assemble"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/config"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/facts"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/helpers"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/master"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/network"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/traplog"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/layers/network/sftp"
)

// Kind is the factory key of this layer.
var Kind = assemble.NetworkKind(config.NetworkServiceTypeSSH)

// Port is the SSH port.
const Port = 22

// Version is the server's identification string: OpenSSH on Ubuntu 22.04.
const Version = "SSH-2.0-OpenSSH_8.9p1 Ubuntu-3ubuntu0.10"

var errDenied = errors.New("permission denied")

// Layer is one SSH server.
type Layer struct {
	spec assemble.LayerSpec

	// set by Build
	mode   string
	keys   map[string]string // base64 public key of every planted ssh key -> token id
	accept map[string]bool   // keys faithful mode lets in
	user   string            // login user of the bound key; "" = any
	host   string            // host name the shell shows
	signer xssh.Signer
	files  sftp.Tree // the sftp subsystem's files; nil = no sftp service
	home   string    // where an sftp client starts

	// set by Start
	svc network.Service
}

// New is the factory constructor.
func New(spec assemble.LayerSpec) (master.Layer, error) { return &Layer{spec: spec}, nil }

func (l *Layer) Kind() string { return Kind }

// Build collects the planted keys and sets up the host key.
func (l *Layer) Build(_ context.Context, in facts.Facts) (facts.Facts, error) {
	l.mode = in[master.RealismKey]
	if !config.NetworkRealismLevel(l.mode).Valid() {
		return nil, fmt.Errorf("unknown network realism %q", l.mode)
	}
	seed, err := strconv.ParseUint(in[facts.RunSeed], 10, 64)
	if err != nil {
		return nil, fmt.Errorf("fact %s: %w", facts.RunSeed, err)
	}
	l.keys, l.accept = map[string]string{}, map[string]bool{}
	for k, v := range in {
		rest, ok := strings.CutPrefix(k, "token.")
		id, isKey := strings.CutSuffix(rest, "."+facts.TokenPublicKey)
		if ok && isKey && v != "" {
			l.keys[v] = id
		}
	}
	hostSeed := helpers.Bytes(helpers.NewRand(helpers.Salt(seed, "ssh/"+l.spec.ID)), ed25519.SeedSize)
	l.host = "ubuntu"
	if b := l.spec.Bind; b != "" {
		if t := in[facts.TokenKey(b, facts.TokenType)]; t != string(config.TokenTypeSSHPrivateKey) {
			return nil, fmt.Errorf("bound token %q is %q, not an %s", b, t, config.TokenTypeSSHPrivateKey)
		}
		l.accept[in[facts.TokenKey(b, facts.TokenPublicKey)]] = true
		l.user = in[facts.TokenKey(b, facts.TokenUser)]
		if alias := in[facts.TokenKey(b, facts.TokenHost)]; alias != "" {
			l.host = alias
		}
		if hs := in[facts.TokenKey(b, facts.TokenHostKeySeed)]; hs != "" {
			if hostSeed, err = hex.DecodeString(hs); err != nil || len(hostSeed) != ed25519.SeedSize {
				return nil, fmt.Errorf("fact %s: bad seed", facts.TokenKey(b, facts.TokenHostKeySeed))
			}
		}
	} else {
		for k := range l.keys {
			l.accept[k] = true
		}
	}
	if l.mode == string(config.NetworkRealismLevelFaithful) && len(l.accept) == 0 {
		return nil, errors.New("faithful ssh: no ssh key is planted, so no login could succeed")
	}
	if l.signer, err = xssh.NewSignerFromKey(ed25519.NewKeyFromSeed(hostSeed)); err != nil {
		return nil, err
	}
	for _, svc := range l.spec.Services {
		if svc.NetworkServiceType == config.NetworkServiceTypeSFTP {
			// shortcut: unbound, any user may log in but the home is /home/ubuntu; fine while sandboxes bind ssh.
			user := cmp.Or(l.user, "ubuntu")
			l.home = "/home/" + user
			if l.files, err = sftp.NewTree(in, l.spec.Bind, user, time.Now()); err != nil {
				return nil, err
			}
		}
	}
	return facts.Facts{facts.NetKey(l.spec.ID, facts.NetMode): l.mode}, nil
}

// Start serves port 22.
func (l *Layer) Start(ctx context.Context, rt master.Runtime, emit func(traplog.Event)) error {
	lr, ok := rt.(network.PortListener)
	if !ok {
		return errors.New("runtime cannot provide a tcp port for the ssh service")
	}
	ln, err := lr.ListenTCP(ctx, l.spec.ID, Port)
	if err != nil {
		return err
	}
	l.svc = network.Service{Source: Kind, Protocol: "ssh", Mode: l.mode, Keys: l.keys,
		Generic: l.serve, Faithful: l.serve}
	if err := l.svc.Serve(ln, emit); err != nil {
		ln.Close()
		return err
	}
	return nil
}

// serve runs one SSH connection. Generic and faithful differ only in what
// the auth callbacks let in.
func (l *Layer) serve(c net.Conn, emit func(traplog.Event)) {
	faithful := l.mode == string(config.NetworkRealismLevelFaithful)
	cfg := &xssh.ServerConfig{
		ServerVersion: Version,
		// called once per offered key, before the client proves it holds it
		PublicKeyCallback: func(m xssh.ConnMetadata, k xssh.PublicKey) (*xssh.Permissions, error) {
			pub := base64.StdEncoding.EncodeToString(k.Marshal())
			l.svc.Login(emit, m.User(), "publickey", pub)
			if faithful && l.accept[pub] && (l.user == "" || m.User() == l.user) {
				return nil, nil
			}
			return nil, errDenied
		},
		PasswordCallback: func(m xssh.ConnMetadata, pw []byte) (*xssh.Permissions, error) {
			l.svc.Login(emit, m.User(), "password", string(pw))
			return nil, errDenied
		},
	}
	cfg.AddHostKey(l.signer)
	conn, chans, reqs, err := xssh.NewServerConn(c, cfg)
	if err != nil {
		return
	}
	defer conn.Close()
	go xssh.DiscardRequests(reqs)
	var wg sync.WaitGroup
	defer wg.Wait()
	for nc := range chans {
		if nc.ChannelType() != "session" {
			_ = nc.Reject(xssh.Prohibited, "administratively prohibited")
			continue
		}
		ch, creqs, err := nc.Accept()
		if err != nil {
			continue
		}
		wg.Add(1)
		go func() { defer wg.Done(); l.session(ch, creqs, conn.User(), emit) }()
	}
}

// Stop closes the port and every open connection.
func (l *Layer) Stop(ctx context.Context) error { return l.svc.Stop(ctx) }
