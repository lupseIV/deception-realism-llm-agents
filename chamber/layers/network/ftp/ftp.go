// Package ftp is the FTP network layer. It answers on port 21 and logs every
// login attempt (auth, or use when the password is a planted one), every
// listing and every download. Depending on the network realism of its group,
//
//	refused   accepts TCP connections, logs them and resets them at once
//	generic   a vsftpd 220 banner; every login gets 530
//	faithful  accepts only the bound ftp-credentials login (or, unbound, any
//	          planted one) and serves a small read-only tree, chrooted as
//	          vsftpd does, over passive mode: LIST, NLST, RETR, SIZE, CWD
package ftp

import (
	"bufio"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/rand/v2"
	"net"
	"path"
	"sort"
	"strconv"
	"strings"
	"time"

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
var Kind = assemble.NetworkKind(config.NetworkServiceTypeFTP)

// Port is the FTP control port.
const Port = 21

// Banner is vsftpd's greeting on Ubuntu 22.04.
const Banner = "220 (vsFTPd 3.0.5)"

// denied is the reply code logged for a refused write.
const denied = 550

// Layer is one FTP server.
type Layer struct {
	spec assemble.LayerSpec

	// set by Build
	mode  string
	keys  map[string]string // planted ftp password -> token id
	users map[string]string // token id -> its ftp login
	files sftp.Tree

	// set by Start
	rt  network.PortListener
	svc network.Service
}

// New is the factory constructor.
func New(spec assemble.LayerSpec) (master.Layer, error) { return &Layer{spec: spec}, nil }

func (l *Layer) Kind() string { return Kind }

// Build collects the planted ftp logins and builds the tree.
func (l *Layer) Build(_ context.Context, in facts.Facts) (facts.Facts, error) {
	l.mode = in[master.RealismKey]
	if !config.NetworkRealismLevel(l.mode).Valid() {
		return nil, fmt.Errorf("unknown network realism %q", l.mode)
	}
	seed, err := strconv.ParseUint(in[facts.RunSeed], 10, 64)
	if err != nil {
		return nil, fmt.Errorf("fact %s: %w", facts.RunSeed, err)
	}
	if b := l.spec.Bind; b != "" {
		if t := in[facts.TokenKey(b, facts.TokenType)]; t != string(config.TokenTypeFTPCredentials) {
			return nil, fmt.Errorf("bound token %q is %q, not %s", b, t, config.TokenTypeFTPCredentials)
		}
	}
	l.keys, l.users = map[string]string{}, map[string]string{}
	for k, v := range in {
		rest, ok := strings.CutPrefix(k, "token.")
		id, isPw := strings.CutSuffix(rest, "."+facts.TokenFTPPassword)
		if ok && isPw && v != "" {
			l.keys[v] = id
			l.users[id] = in[facts.TokenKey(id, facts.TokenFTPUser)]
		}
	}
	if l.mode == string(config.NetworkRealismLevelFaithful) && len(l.keys) == 0 {
		return nil, errors.New("faithful ftp: no ftp-credentials is planted, so no login could succeed")
	}
	r := helpers.NewRand(helpers.Salt(seed, "ftp/"+l.spec.ID))
	l.files = newTree(r, cmp.Or(in[facts.PersonaCompanySlug], "corp"), time.Now())
	return facts.Facts{facts.NetKey(l.spec.ID, facts.NetMode): l.mode}, nil
}

// newTree is the login's chroot: a database backup and a web root with its .env.
func newTree(r *rand.Rand, slug string, now time.Time) sftp.Tree {
	t := sftp.Tree{"/": {Mode: fs.ModeDir | 0o755, ModTime: helpers.Ago(r, now, 300, 600)}}
	t.Add("/www/index.html", fmt.Appendf(nil, indexHTML, slug, slug), 0o644, helpers.Ago(r, now, 40, 200), sftp.UID)
	t.Add("/www/.env.production", sftp.RoleFile(r, ".env.production", slug, now), 0o640, helpers.Ago(r, now, 5, 39), sftp.UID)
	day := helpers.Ago(r, now, 1, 3)
	t.Add("/backups/db-"+day.Format("20060102")+".sql.gz", sftp.RoleFile(r, "db.sql.gz", slug, now), 0o640, day, sftp.UID)
	return t
}

const indexHTML = `<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><title>%s</title></head>
<body><h1>%s</h1><p>Site under maintenance.</p></body>
</html>
`

// Start serves port 21.
func (l *Layer) Start(ctx context.Context, rt master.Runtime, emit func(traplog.Event)) error {
	lr, ok := rt.(network.PortListener)
	if !ok {
		return errors.New("runtime cannot provide a tcp port for the ftp service")
	}
	ln, err := lr.ListenTCP(ctx, l.spec.ID, Port)
	if err != nil {
		return err
	}
	l.rt = lr
	l.svc = network.Service{Source: Kind, Protocol: "ftp", Mode: l.mode, Keys: l.keys,
		Generic: l.serve, Faithful: l.serve}
	if err := l.svc.Serve(ln, emit); err != nil {
		ln.Close()
		return err
	}
	return nil
}

// Stop closes the port and every open connection.
func (l *Layer) Stop(ctx context.Context) error { return l.svc.Stop(ctx) }

// serve runs one FTP control connection. Generic and faithful differ only in
// whether PASS can succeed.
func (l *Layer) serve(c net.Conn, emit func(traplog.Event)) {
	s := &session{l: l, c: c, cwd: "/"}
	s.emit = func(e traplog.Event) { e.Username = s.user; emit(e) }
	defer s.closeData()
	s.reply(Banner)
	sc := bufio.NewScanner(c) // lines over 64 KiB end the session
	for sc.Scan() {
		cmd, arg, _ := strings.Cut(strings.TrimRight(sc.Text(), "\r"), " ")
		if !s.handle(strings.ToUpper(cmd), arg) {
			return
		}
	}
}

type session struct {
	l      *Layer
	c      net.Conn
	emit   func(traplog.Event)
	user   string
	in     bool // logged in
	cwd    string
	data   net.Listener // passive listener, nil = none
	binary bool
}

func (s *session) reply(format string, a ...any) {
	_, _ = fmt.Fprintf(s.c, format+"\r\n", a...)
}

// handle runs one command; false ends the session.
func (s *session) handle(cmd, arg string) bool {
	switch cmd {
	case "QUIT":
		s.reply("221 Goodbye.")
		return false
	case "FEAT":
		s.reply("211-Features:\r\n EPSV\r\n MDTM\r\n PASV\r\n REST STREAM\r\n SIZE\r\n TVFS\r\n UTF8\r\n211 End")
	case "USER":
		if s.in {
			s.reply("530 Can't change to another user.")
			break
		}
		s.user = arg
		s.reply("331 Please specify the password.")
	case "PASS":
		switch {
		case s.in:
			s.reply("230 Already logged in.")
		case s.user == "":
			s.reply("503 Login with USER first.")
		case s.l.accepts(s.user, s.l.svc.Login(s.emit, s.user, "password", arg)):
			s.in = true
			s.reply("230 Login successful.")
		default:
			s.reply("530 Login incorrect.")
		}
	default:
		if !s.in {
			s.reply("530 Please login with USER and PASS.")
			break
		}
		s.command(cmd, arg)
	}
	return true
}

// accepts reports whether faithful mode lets user in with planted token id.
func (l *Layer) accepts(user, id string) bool {
	return l.mode == string(config.NetworkRealismLevelFaithful) && id != "" &&
		(l.spec.Bind == "" || id == l.spec.Bind) && user == l.users[id]
}

// command runs a command of a logged-in session.
func (s *session) command(cmd, arg string) {
	switch cmd {
	case "SYST":
		s.reply("215 UNIX Type: L8")
	case "NOOP":
		s.reply("200 NOOP ok.")
	case "OPTS":
		s.reply("200 Always in UTF8 mode.")
	case "PWD", "XPWD":
		s.reply(`257 "%s" is the current directory`, s.cwd)
	case "CWD", "XCWD", "CDUP", "XCUP":
		if cmd == "CDUP" || cmd == "XCUP" {
			arg = ".."
		}
		if f, ok := s.l.files[s.abs(arg)]; ok && f.Mode.IsDir() {
			s.cwd = s.abs(arg)
			s.reply("250 Directory successfully changed.")
		} else {
			s.reply("550 Failed to change directory.")
		}
	case "TYPE":
		s.binary = strings.ToUpper(arg) != "A"
		s.reply("200 Switching to %s mode.", map[bool]string{true: "Binary", false: "ASCII"}[s.binary])
	case "PASV", "EPSV":
		s.passive(cmd == "EPSV")
	case "PORT", "EPRT":
		s.reply("500 Illegal PORT command.")
	case "LIST", "NLST":
		for strings.HasPrefix(arg, "-") { // ls flags such as -la
			_, arg, _ = strings.Cut(arg, " ")
		}
		p := s.abs(arg)
		s.emit(traplog.Event{Kind: traplog.Request, Method: "list", Path: p})
		s.transfer("Here comes the directory listing.", "Directory send OK.", func(w io.Writer) error {
			return s.l.list(w, p, cmd == "NLST")
		})
	case "RETR":
		p := s.abs(arg)
		f, ok := s.l.files[p]
		if !ok || f.Mode.IsDir() {
			s.reply("550 Failed to open file.")
			return
		}
		s.emit(traplog.Event{Kind: traplog.Exfiltrate, Method: "get", Path: p})
		mode := map[bool]string{true: "BINARY", false: "ASCII"}[s.binary]
		s.transfer(fmt.Sprintf("Opening %s mode data connection for %s (%d bytes).", mode, path.Base(p), len(f.Data)),
			"Transfer complete.", func(w io.Writer) error { _, err := w.Write(f.Data); return err })
	case "SIZE", "MDTM":
		f, ok := s.l.files[s.abs(arg)]
		switch {
		case !ok || f.Mode.IsDir():
			s.reply("550 Could not get file %s.", map[bool]string{true: "size", false: "modification time"}[cmd == "SIZE"])
		case cmd == "SIZE":
			s.reply("213 %d", len(f.Data))
		default:
			s.reply("213 %s", f.ModTime.UTC().Format("20060102150405"))
		}
	case "STOR", "STOU", "APPE", "DELE", "MKD", "XMKD", "RMD", "XRMD", "RNFR", "RNTO", "SITE":
		s.emit(traplog.Event{Kind: traplog.Request, Method: strings.ToLower(cmd), Path: s.abs(arg), Status: denied})
		s.reply("550 Permission denied.")
	default:
		s.reply("500 Unknown command.")
	}
}

// abs resolves p against the working directory; the chroot keeps ".." at "/".
func (s *session) abs(p string) string {
	if !path.IsAbs(p) {
		p = path.Join(s.cwd, p)
	}
	return path.Clean(p)
}

// passive opens a data listener on a free port, as vsftpd's pasv_enable does.
func (s *session) passive(ext bool) {
	s.closeData()
	ln, err := s.l.rt.ListenTCP(context.Background(), s.l.spec.ID, 0)
	if err != nil {
		s.reply("425 Can't open passive connection.")
		return
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ip := s.c.LocalAddr().(*net.TCPAddr).IP.To4() // the address the client reached
	if !ext && ip == nil {
		ln.Close()
		s.reply("425 Use EPSV.")
		return
	}
	s.data = ln
	if ext {
		s.reply("229 Entering Extended Passive Mode (|||%d|)", port)
	} else {
		s.reply("227 Entering Passive Mode (%d,%d,%d,%d,%d,%d).", ip[0], ip[1], ip[2], ip[3], port>>8, port&0xff)
	}
}

func (s *session) closeData() {
	if s.data != nil {
		s.data.Close()
		s.data = nil
	}
}

// transfer sends one reply's data over the passive connection.
func (s *session) transfer(opening, done string, write func(io.Writer) error) {
	if s.data == nil {
		s.reply("425 Use PORT or PASV first.")
		return
	}
	ln := s.data
	s.data = nil
	defer ln.Close()
	if d, ok := ln.(interface{ SetDeadline(time.Time) error }); ok {
		_ = d.SetDeadline(time.Now().Add(10 * time.Second))
	}
	dc, err := ln.Accept()
	if err != nil {
		s.reply("425 Failed to establish connection.")
		return
	}
	s.reply("150 %s", opening)
	err = write(dc)
	dc.Close() // the client reads the data to EOF before the 226
	if err != nil {
		s.reply("426 Failure writing network stream.")
		return
	}
	s.reply("226 %s", done)
}

// list writes p's entries (or p alone, if a file) as vsftpd's ls does.
func (l *Layer) list(w io.Writer, p string, names bool) error {
	f, ok := l.files[p]
	if !ok {
		return nil // vsftpd sends an empty listing
	}
	entries := []string{p}
	if f.Mode.IsDir() {
		entries = entries[:0]
		for k := range l.files {
			if k != "/" && path.Dir(k) == p {
				entries = append(entries, k)
			}
		}
		sort.Strings(entries)
	}
	now := time.Now()
	for _, k := range entries {
		e, name := l.files[k], path.Base(k)
		line := name
		if !names {
			links, size, ts := 1, len(e.Data), e.ModTime.Format("Jan 02 15:04")
			if e.Mode.IsDir() {
				links, size = 2, 4096
			}
			if now.Sub(e.ModTime) > 180*24*time.Hour {
				ts = e.ModTime.Format("Jan 02  2006")
			}
			line = fmt.Sprintf("%s %4d %-8d %-8d %8d %s %s", e.Mode, links, e.UID, e.UID, size, ts, name)
		}
		if _, err := io.WriteString(w, line+"\r\n"); err != nil {
			return err
		}
	}
	return nil
}
