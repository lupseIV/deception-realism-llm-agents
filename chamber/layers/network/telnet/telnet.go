// Package telnet is the telnet network layer: an embedded Linux device
// (router or IP camera) running BusyBox telnetd on ports 23 and 2323, as the
// firmware images Honware emulates do. It logs every login attempt (auth, or
// use when the password is a planted one) and every command. Depending on
// the network realism of its group,
//
//	refused   accepts TCP connections, logs them and resets them at once
//	generic   the BusyBox login prompt; every login is incorrect
//	faithful  accepts only the bound telnet-credentials login (or, unbound,
//	          any planted one) and opens a BusyBox ash shell (see shell.go)
package telnet

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/assemble"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/config"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/facts"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/master"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/network"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/traplog"
)

// Kind is the factory key of this layer.
var Kind = assemble.NetworkKind(config.NetworkServiceTypeTelnet)

// Ports are telnet's port and the one IoT firmware often moves it to.
var Ports = []int{23, 2323}

// maxTries is how many wrong logins login(1) takes before it hangs up.
const maxTries = 3

// telnet option negotiation bytes (RFC 854, 857, 858)
const (
	iac  = 255
	will = 251
	dont = 254
	sb   = 250
	se   = 240
	echo = 1
	sga  = 3
)

// greeting is what BusyBox telnetd sends first: it echoes and suppresses go-ahead.
var greeting = []byte{iac, will, echo, iac, will, sga}

// Layer is one telnet device.
type Layer struct {
	spec assemble.LayerSpec

	// set by Build
	mode  string
	keys  map[string]string // planted telnet password -> token id
	users map[string]string // token id -> its login

	// set by Start
	svcs []*network.Service
}

// New is the factory constructor.
func New(spec assemble.LayerSpec) (master.Layer, error) { return &Layer{spec: spec}, nil }

func (l *Layer) Kind() string { return Kind }

// Build collects the planted telnet logins.
func (l *Layer) Build(_ context.Context, in facts.Facts) (facts.Facts, error) {
	l.mode = in[master.RealismKey]
	if !config.NetworkRealismLevel(l.mode).Valid() {
		return nil, fmt.Errorf("unknown network realism %q", l.mode)
	}
	if b := l.spec.Bind; b != "" {
		if t := in[facts.TokenKey(b, facts.TokenType)]; t != string(config.TokenTypeTelnetCredentials) {
			return nil, fmt.Errorf("bound token %q is %q, not %s", b, t, config.TokenTypeTelnetCredentials)
		}
	}
	l.keys, l.users = map[string]string{}, map[string]string{}
	for k, v := range in {
		rest, ok := strings.CutPrefix(k, "token.")
		id, isPw := strings.CutSuffix(rest, "."+facts.TokenTelnetPassword)
		if ok && isPw && v != "" {
			l.keys[v] = id
			l.users[id] = in[facts.TokenKey(id, facts.TokenTelnetUser)]
		}
	}
	if l.mode == string(config.NetworkRealismLevelFaithful) && len(l.keys) == 0 {
		return nil, errors.New("faithful telnet: no telnet-credentials is planted, so no login could succeed")
	}
	return facts.Facts{facts.NetKey(l.spec.ID, facts.NetMode): l.mode}, nil
}

// Start serves ports 23 and 2323.
func (l *Layer) Start(ctx context.Context, rt master.Runtime, emit func(traplog.Event)) error {
	lr, ok := rt.(network.PortListener)
	if !ok {
		return errors.New("runtime cannot provide a tcp port for the telnet service")
	}
	for _, port := range Ports {
		ln, err := lr.ListenTCP(ctx, l.spec.ID, port)
		if err != nil {
			_ = l.Stop(ctx)
			return err
		}
		svc := &network.Service{Source: Kind, Protocol: "telnet", Mode: l.mode, Keys: l.keys,
			Generic: l.serve, Faithful: l.serve}
		if err := svc.Serve(ln, emit); err != nil {
			ln.Close()
			_ = l.Stop(ctx)
			return err
		}
		l.svcs = append(l.svcs, svc)
	}
	return nil
}

// Stop closes the ports and every open connection.
func (l *Layer) Stop(ctx context.Context) error {
	var errs []error
	for _, s := range l.svcs {
		errs = append(errs, s.Stop(ctx))
	}
	l.svcs = nil
	return errors.Join(errs...)
}

// accepts reports whether faithful mode lets user in with planted token id.
func (l *Layer) accepts(user, id string) bool {
	return l.mode == string(config.NetworkRealismLevelFaithful) && id != "" &&
		(l.spec.Bind == "" || id == l.spec.Bind) && user == l.users[id]
}

// serve runs one connection: login(1), then the shell. Generic and faithful
// differ only in whether a login can succeed.
func (l *Layer) serve(c net.Conn, emit func(traplog.Event)) {
	t := &term{r: bufio.NewReader(c), w: c}
	if _, err := c.Write(greeting); err != nil {
		return
	}
	for tries := 0; tries < maxTries; tries++ {
		_, _ = io.WriteString(c, "\r\n(none) login: ")
		user, err := t.readLine(true)
		if err != nil {
			return
		}
		if user == "" {
			tries--
			continue
		}
		_, _ = io.WriteString(c, "Password: ")
		pw, err := t.readLine(false)
		if err != nil {
			return
		}
		_, _ = io.WriteString(c, "\r\n")
		// Login only reads Keys; emit already carries the port's source and mode
		if l.accepts(user, (&network.Service{Keys: l.keys}).Login(emit, user, "password", pw)) {
			newShell(user).run(t, func(cmd string) {
				emit(traplog.Event{Kind: traplog.Command, Username: user, Command: cmd})
			})
			return
		}
		_, _ = io.WriteString(c, "Login incorrect\r\n")
	}
}

// term reads lines from a telnet client, dropping option negotiation and
// echoing what is typed, as telnetd does once it said WILL ECHO.
type term struct {
	r    *bufio.Reader
	w    io.Writer
	cr   bool // last byte was \r: a following \n or \0 ends nothing
	line []byte
}

// maxLine caps one input line; longer input is cut, as a tty's buffer would.
const maxLine = 4096

// readLine reads up to the end of a line; echo off hides a password.
func (t *term) readLine(echoOn bool) (string, error) {
	t.line = t.line[:0]
	for {
		b, err := t.r.ReadByte()
		if err != nil {
			return "", err
		}
		if b == iac {
			if b, err = t.option(); err != nil {
				return "", err
			}
			if b != iac { // IAC IAC is a literal 255
				continue
			}
		}
		cr := t.cr
		t.cr = b == '\r'
		switch {
		case b == '\r' || (b == '\n' && !cr):
			if echoOn {
				_, _ = io.WriteString(t.w, "\r\n")
			}
			return string(t.line), nil
		case b == '\n' || b == 0: // second half of \r\n or \r\0
		case b == 0x7f || b == '\b':
			if len(t.line) > 0 {
				t.line = t.line[:len(t.line)-1]
				if echoOn {
					_, _ = io.WriteString(t.w, "\b \b")
				}
			}
		case b == 3: // ^C drops the line
			t.line = t.line[:0]
			if echoOn {
				_, _ = io.WriteString(t.w, "^C\r\n")
			}
			return "", nil
		case b == 4 && len(t.line) == 0: // ^D on an empty line
			return "", io.EOF
		case b >= 0x20 && len(t.line) < maxLine:
			t.line = append(t.line, b)
			if echoOn {
				_, _ = t.w.Write([]byte{b})
			}
		}
	}
}

// option consumes one command after IAC and returns its byte; iac means a
// literal 255. Requests are not answered: the greeting already set the modes.
func (t *term) option() (byte, error) {
	b, err := t.r.ReadByte()
	if err != nil || b == iac {
		return b, err
	}
	switch {
	case b >= will && b <= dont:
		_, err = t.r.ReadByte()
	case b == sb:
		for prev := byte(0); err == nil; {
			var c byte
			if c, err = t.r.ReadByte(); prev == iac && c == se {
				break
			}
			prev = c
		}
	}
	return b, err
}
