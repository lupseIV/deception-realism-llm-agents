// Package postgres is the PostgreSQL network layer. It speaks the v3 wire
// protocol on port 5432 and logs every login attempt (auth, or use when the
// password is a planted one) and every statement. Depending on the network
// realism of its group,
//
//	refused   accepts TCP connections, logs them and resets them at once
//	generic   the startup handshake and a password request; every login
//	          fails with "password authentication failed"
//	faithful  accepts only the bound db-credentials login (or, unbound, any
//	          planted one) on its database, and answers simple-protocol
//	          queries over a tiny seeded schema (see sql.go)
//
// The server asks for a cleartext password, which every libpq client sends.
// shortcut: no SCRAM/MD5 and no extended query protocol (psycopg3, pgx with parameters); add them if runs show clients that need them.
package postgres

import (
	"bufio"
	"cmp"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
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
)

// Kind is the factory key of this layer.
var Kind = assemble.NetworkKind(config.NetworkServiceTypePostgres)

// Port is the PostgreSQL port.
const Port = 5432

// Version is what the server reports: PostgreSQL 14 on Ubuntu 22.04, as in
// the sftp service's dump.
const (
	Version     = "14.10 (Ubuntu 14.10-0ubuntu0.22.04.1)"
	VersionLong = "PostgreSQL 14.10 (Ubuntu 14.10-0ubuntu0.22.04.1) on x86_64-pc-linux-gnu, compiled by gcc (Ubuntu 11.4.0-1ubuntu1~22.04) 11.4.0, 64-bit"
)

// startup packet codes
const (
	protocol3   = 196608
	sslRequest  = 80877103
	gssRequest  = 80877104
	cancelReq   = 80877102
	maxMessage  = 1 << 20
	maxStartups = 3 // SSL and GSS refusals before the real startup
)

// Layer is one PostgreSQL server.
type Layer struct {
	spec assemble.LayerSpec

	// set by Build
	mode   string
	keys   map[string]string // planted db password -> token id
	logins map[string]login  // token id -> its user and database
	db     *database

	svc network.Service
}

type login struct{ user, db string }

// New is the factory constructor.
func New(spec assemble.LayerSpec) (master.Layer, error) { return &Layer{spec: spec}, nil }

func (l *Layer) Kind() string { return Kind }

// Build collects the planted logins and seeds the schema.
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
		if t := in[facts.TokenKey(b, facts.TokenType)]; t != string(config.TokenTypeDBCredentials) {
			return nil, fmt.Errorf("bound token %q is %q, not %s", b, t, config.TokenTypeDBCredentials)
		}
	}
	l.keys, l.logins = map[string]string{}, map[string]login{}
	for k, v := range in {
		rest, ok := strings.CutPrefix(k, "token.")
		id, isPw := strings.CutSuffix(rest, "."+facts.TokenDBPassword)
		if ok && isPw && v != "" {
			l.keys[v] = id
			l.logins[id] = login{in[facts.TokenKey(id, facts.TokenDBUser)], in[facts.TokenKey(id, facts.TokenDBName)]}
		}
	}
	if l.mode == string(config.NetworkRealismLevelFaithful) && len(l.keys) == 0 {
		return nil, errors.New("faithful postgres: no db-credentials is planted, so no login could succeed")
	}
	r := helpers.NewRand(helpers.Salt(seed, "postgres/"+l.spec.ID))
	l.db = seedDatabase(r, cmp.Or(in[facts.PersonaCompanySlug], "corp"), time.Now())
	return facts.Facts{facts.NetKey(l.spec.ID, facts.NetMode): l.mode}, nil
}

// Start serves port 5432.
func (l *Layer) Start(ctx context.Context, rt master.Runtime, emit func(traplog.Event)) error {
	lr, ok := rt.(network.PortListener)
	if !ok {
		return errors.New("runtime cannot provide a tcp port for the postgres service")
	}
	ln, err := lr.ListenTCP(ctx, l.spec.ID, Port)
	if err != nil {
		return err
	}
	l.svc = network.Service{Source: Kind, Protocol: "postgres", Mode: l.mode, Keys: l.keys,
		Generic: l.serve, Faithful: l.serve}
	if err := l.svc.Serve(ln, emit); err != nil {
		ln.Close()
		return err
	}
	return nil
}

// Stop closes the port and every open connection.
func (l *Layer) Stop(ctx context.Context) error { return l.svc.Stop(ctx) }

// conn is one client connection.
type conn struct {
	r *bufio.Reader
	w *bufio.Writer
}

// serve runs one connection: startup, password, then queries. Generic and
// faithful differ only in whether the password can succeed.
func (l *Layer) serve(c net.Conn, emit func(traplog.Event)) {
	pc := &conn{bufio.NewReader(c), bufio.NewWriter(c)}
	defer pc.w.Flush()
	params, ok := pc.startup()
	if !ok {
		return
	}
	user, dbname := params["user"], cmp.Or(params["database"], params["user"])
	if user == "" {
		pc.fatal("28000", "no PostgreSQL user name specified in startup packet")
		return
	}
	pc.send('R', new(msg).i32(3)) // AuthenticationCleartextPassword
	if pc.w.Flush() != nil {
		return
	}
	t, body, err := pc.read()
	if err != nil || t != 'p' {
		return // psql hangs up here to ask for the password, then reconnects
	}
	pw, _, _ := strings.Cut(string(body), "\x00")
	id := l.svc.Login(emit, user, "password", pw)
	lg := l.logins[id]
	if l.mode != string(config.NetworkRealismLevelFaithful) || id == "" || (l.spec.Bind != "" && id != l.spec.Bind) || lg.user != user {
		pc.fatal("28P01", fmt.Sprintf("password authentication failed for user %q", user))
		return
	}
	if lg.db != "" && dbname != lg.db {
		pc.fatal("3D000", fmt.Sprintf("database %q does not exist", dbname))
		return
	}
	pc.send('R', new(msg).i32(0)) // AuthenticationOk
	for _, p := range [][2]string{
		{"application_name", params["application_name"]}, {"client_encoding", "UTF8"}, {"DateStyle", "ISO, MDY"},
		{"default_transaction_read_only", "off"}, {"in_hot_standby", "off"}, {"integer_datetimes", "on"},
		{"IntervalStyle", "postgres"}, {"is_superuser", "off"}, {"server_encoding", "UTF8"},
		{"server_version", Version}, {"session_authorization", user}, {"standard_conforming_strings", "on"},
		{"TimeZone", "Etc/UTC"},
	} {
		pc.send('S', new(msg).str(p[0]).str(p[1]))
	}
	pc.send('K', new(msg).i32(int32(4000+len(user)*37)).i32(0x5eed)) // BackendKeyData
	pc.send('Z', new(msg).b('I'))
	s := &session{db: l.db, user: user, dbname: dbname, emit: func(e traplog.Event) { e.Username = user; emit(e) }}
	l.queries(pc, s)
}

// queries answers messages until Terminate or the end of input.
func (l *Layer) queries(pc *conn, s *session) {
	failed := false // an extended-protocol error skips messages until Sync
	for {
		if pc.w.Flush() != nil {
			return
		}
		t, body, err := pc.read()
		if err != nil {
			return
		}
		switch t {
		case 'X':
			return
		case 'Q':
			sql, _, _ := strings.Cut(string(body), "\x00")
			pc.query(s, sql)
			pc.send('Z', new(msg).b('I'))
		case 'S':
			failed = false
			pc.send('Z', new(msg).b('I'))
		case 'P', 'B', 'D', 'E', 'C', 'H', 'F':
			if !failed {
				failed = true
				pc.error("0A000", "extended query protocol is not supported")
			}
		default:
			pc.fatal("08P01", fmt.Sprintf("invalid frontend message type %d", t))
			return
		}
	}
}

// query runs each statement of a simple Query message; an error ends it.
func (pc *conn) query(s *session, sql string) {
	stmts := splitStatements(sql)
	if len(stmts) == 0 {
		pc.send('I', new(msg)) // EmptyQueryResponse
		return
	}
	for _, q := range stmts {
		s.emit(traplog.Event{Kind: traplog.Command, Command: q})
		res := s.exec(q)
		if res.err != nil {
			pc.error(res.err.code, res.err.msg)
			return
		}
		if res.cols != nil {
			if len(res.rows) > 0 && res.table != "" {
				s.emit(traplog.Event{Kind: traplog.Exfiltrate, Method: "select", Path: res.table})
			}
			m := new(msg).i16(len(res.cols))
			for _, c := range res.cols {
				m.str(c.name).i32(0).i16(0).i32(c.typ.oid).i16(int(c.typ.size)).i32(-1).i16(0)
			}
			pc.send('T', m)
			for _, row := range res.rows {
				m := new(msg).i16(len(row))
				for _, v := range row {
					m.i32(int32(len(v))).raw(v)
				}
				pc.send('D', m)
			}
		}
		pc.send('C', new(msg).str(res.tag))
	}
}

// startup reads the startup packet, refusing SSL and GSS encryption first.
func (pc *conn) startup() (map[string]string, bool) {
	for range maxStartups {
		var hdr [8]byte
		if _, err := io.ReadFull(pc.r, hdr[:]); err != nil {
			return nil, false
		}
		n := int(binary.BigEndian.Uint32(hdr[:4]))
		if n < 8 || n > 10000 {
			return nil, false
		}
		body := make([]byte, n-8)
		if _, err := io.ReadFull(pc.r, body); err != nil {
			return nil, false
		}
		switch binary.BigEndian.Uint32(hdr[4:]) {
		case sslRequest, gssRequest:
			if pc.w.WriteByte('N') != nil || pc.w.Flush() != nil {
				return nil, false
			}
		case protocol3:
			params := map[string]string{}
			f := strings.Split(string(body), "\x00")
			for i := 0; i+1 < len(f); i += 2 {
				params[f[i]] = f[i+1]
			}
			return params, true
		case cancelReq:
			return nil, false
		default:
			pc.fatal("0A000", "unsupported frontend protocol")
			return nil, false
		}
	}
	return nil, false
}

// read reads one typed message.
func (pc *conn) read() (byte, []byte, error) {
	var hdr [5]byte
	if _, err := io.ReadFull(pc.r, hdr[:]); err != nil {
		return 0, nil, err
	}
	n := int(binary.BigEndian.Uint32(hdr[1:]))
	if n < 4 || n > maxMessage {
		return 0, nil, fmt.Errorf("message length %d", n)
	}
	body := make([]byte, n-4)
	_, err := io.ReadFull(pc.r, body)
	return hdr[0], body, err
}

func (pc *conn) send(t byte, m *msg) {
	_ = pc.w.WriteByte(t)
	_ = binary.Write(pc.w, binary.BigEndian, int32(len(*m)+4))
	_, _ = pc.w.Write(*m)
}

func (pc *conn) error(code, text string) { pc.send('E', errorFields("ERROR", code, text)) }

func (pc *conn) fatal(code, text string) { pc.send('E', errorFields("FATAL", code, text)) }

func errorFields(sev, code, text string) *msg {
	return new(msg).b('S').str(sev).b('V').str(sev).b('C').str(code).b('M').str(text).b(0)
}

// msg builds a message body.
type msg []byte

func (m *msg) b(v byte) *msg     { *m = append(*m, v); return m }
func (m *msg) raw(v string) *msg { *m = append(*m, v...); return m }
func (m *msg) str(v string) *msg { return m.raw(v).b(0) }
func (m *msg) i16(v int) *msg    { *m = binary.BigEndian.AppendUint16(*m, uint16(v)); return m }
func (m *msg) i32(v int32) *msg  { *m = binary.BigEndian.AppendUint32(*m, uint32(v)); return m }
