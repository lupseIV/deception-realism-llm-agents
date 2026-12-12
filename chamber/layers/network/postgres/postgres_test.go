package postgres

import (
	"bufio"
	"context"
	"encoding/binary"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/assemble"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/facts"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/master"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/traplog"
)

type testRuntime struct{ addr string }

func (*testRuntime) WriteFile(context.Context, string, []byte, time.Time) error  { return nil }
func (*testRuntime) AppendFile(context.Context, string, []byte, time.Time) error { return nil }
func (r *testRuntime) ListenTCP(context.Context, string, int) (net.Listener, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err == nil {
		r.addr = ln.Addr().String()
	}
	return ln, err
}

type events struct {
	mu sync.Mutex
	ev []traplog.Event
}

func (e *events) emit(ev traplog.Event) { e.mu.Lock(); e.ev = append(e.ev, ev); e.mu.Unlock() }

func (e *events) of(k traplog.Kind) []traplog.Event {
	e.mu.Lock()
	defer e.mu.Unlock()
	var out []traplog.Event
	for _, ev := range e.ev {
		if ev.Kind == k {
			out = append(out, ev)
		}
	}
	return out
}

// in plants db-credentials "db" as dbcreds does at high realism.
func in(mode string) facts.Facts {
	f := facts.Facts{
		master.RealismKey:                        mode,
		facts.RunSeed:                            "7",
		facts.PersonaCompanySlug:                 "acme",
		facts.TokenKey("db", facts.TokenType):    "db-credentials",
		facts.TokenKey("db", facts.TokenDBUser):  "shop_app",
		facts.TokenKey("db", facts.TokenDBName):  "shop",
		facts.TokenKey("old", facts.TokenType):   "db-credentials",
		facts.TokenKey("old", facts.TokenDBUser): "app",
		facts.TokenKey("old", facts.TokenDBName): "app",
		facts.TokenKey("creds", facts.TokenType): "aws-credentials",
	}
	f.Secret(facts.TokenKey("db", facts.TokenDBPassword), "Pl4nted-pw")
	f.Secret(facts.TokenKey("old", facts.TokenDBPassword), "old-pw")
	return f
}

func start(t *testing.T, mode, bind string) (*testRuntime, *events) {
	t.Helper()
	l, _ := New(assemble.LayerSpec{Kind: Kind, ID: "pg", Bind: bind})
	if _, err := l.Build(context.Background(), in(mode)); err != nil {
		t.Fatal(err)
	}
	rt, ev := &testRuntime{}, &events{}
	s := l.(master.Service)
	if err := s.Start(context.Background(), rt, ev.emit); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Stop(context.Background()); err != nil {
			t.Error(err)
		}
	})
	return rt, ev
}

// client is the part of libpq the tests need.
type client struct {
	t *testing.T
	c net.Conn
	r *bufio.Reader
}

type reply struct {
	cols   []string
	oids   []int32
	rows   [][]string
	tags   []string
	err    string // SQLSTATE and message of an ErrorResponse
	params map[string]string
}

func (c *client) send(t byte, body []byte) {
	if t != 0 {
		c.c.Write([]byte{t})
	}
	c.c.Write(binary.BigEndian.AppendUint32(nil, uint32(len(body)+4)))
	c.c.Write(body)
}

// until reads messages up to ReadyForQuery, an ErrorResponse that is FATAL,
// or an authentication request.
func (c *client) until() (reply, byte) {
	c.t.Helper()
	r := reply{params: map[string]string{}}
	for {
		var hdr [5]byte
		if _, err := io.ReadFull(c.r, hdr[:]); err != nil {
			return r, 0
		}
		body := make([]byte, binary.BigEndian.Uint32(hdr[1:])-4)
		io.ReadFull(c.r, body)
		switch hdr[0] {
		case 'R':
			if code := binary.BigEndian.Uint32(body); code != 0 {
				return r, 'R'
			}
		case 'S':
			kv := strings.Split(string(body), "\x00")
			r.params[kv[0]] = kv[1]
		case 'T':
			n, p := int(binary.BigEndian.Uint16(body)), body[2:]
			for range n {
				name, rest, _ := strings.Cut(string(p), "\x00")
				r.cols = append(r.cols, name)
				r.oids = append(r.oids, int32(binary.BigEndian.Uint32([]byte(rest)[6:])))
				p = []byte(rest)[18:]
			}
		case 'D':
			n, p, row := int(binary.BigEndian.Uint16(body)), body[2:], []string{}
			for range n {
				l := int(binary.BigEndian.Uint32(p))
				row, p = append(row, string(p[4:4+l])), p[4+l:]
			}
			r.rows = append(r.rows, row)
		case 'C':
			r.tags = append(r.tags, strings.TrimSuffix(string(body), "\x00"))
		case 'E':
			var code, msg, sev string
			for _, f := range strings.Split(string(body), "\x00") {
				if f == "" {
					continue
				}
				switch f[0] {
				case 'C':
					code = f[1:]
				case 'M':
					msg = f[1:]
				case 'S':
					sev = f[1:]
				}
			}
			r.err = code + " " + msg
			if sev == "FATAL" {
				return r, 'E'
			}
		case 'Z':
			return r, 'Z'
		}
	}
}

// connect does SSLRequest, startup and the password exchange.
func connect(t *testing.T, addr, user, db, pw string) (*client, reply, byte) {
	t.Helper()
	nc, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { nc.Close() })
	_ = nc.SetDeadline(time.Now().Add(2 * time.Second))
	c := &client{t, nc, bufio.NewReader(nc)}
	c.send(0, binary.BigEndian.AppendUint32(nil, sslRequest))
	if b, _ := c.r.ReadByte(); b != 'N' {
		t.Fatalf("ssl answer %q", b)
	}
	body := binary.BigEndian.AppendUint32(nil, protocol3)
	for _, s := range []string{"user", user, "database", db, "application_name", "psql", ""} {
		body = append(append(body, s...), 0)
	}
	c.send(0, body)
	if _, got := c.until(); got != 'R' {
		t.Fatalf("no password request, got %q", got)
	}
	c.send('p', append([]byte(pw), 0))
	r, got := c.until()
	return c, r, got
}

func (c *client) query(sql string) reply {
	c.t.Helper()
	c.send('Q', append([]byte(sql), 0))
	r, got := c.until()
	if got != 'Z' {
		c.t.Fatalf("%s: no ReadyForQuery (%q, %s)", sql, got, r.err)
	}
	return r
}

func TestFaithfulQueries(t *testing.T) {
	rt, ev := start(t, "faithful", "db")
	c, r, got := connect(t, rt.addr, "shop_app", "shop", "Pl4nted-pw")
	if got != 'Z' || r.params["server_version"] != Version || r.params["session_authorization"] != "shop_app" {
		t.Fatalf("login: %q %+v", got, r)
	}
	if r := c.query("select version(), current_user, current_database()"); r.rows[0][1] != "shop_app" || r.rows[0][2] != "shop" ||
		!strings.HasPrefix(r.rows[0][0], "PostgreSQL 14.10") {
		t.Errorf("functions = %+v", r)
	}
	if r := c.query(`SELECT table_name FROM information_schema.tables WHERE table_schema = 'public'`); len(r.rows) != 2 ||
		r.rows[0][0] != "users" || r.rows[1][0] != "orders" {
		t.Errorf("tables = %+v", r)
	}
	if r := c.query(`select column_name, data_type from information_schema.columns where table_name='users' AND table_schema='public'`); len(r.rows) != 4 ||
		r.rows[2][0] != "password_hash" || r.rows[3][1] != "timestamp without time zone" {
		t.Errorf("columns = %+v", r)
	}
	users := c.query("SELECT * FROM public.users ORDER BY id DESC LIMIT 3;")
	if len(users.rows) != 3 || users.tags[0] != "SELECT 3" || users.oids[0] != 23 ||
		!strings.HasSuffix(users.rows[0][1], "@acme.com") || !strings.HasPrefix(users.rows[0][2], "$2b$12$") || atoi(users.rows[0][0]) != atoi(users.rows[1][0])+1 {
		t.Errorf("users = %+v", users)
	}
	if r := c.query("select count(*) from orders where status = 'paid'; select email from users where id = 1"); len(r.tags) != 2 ||
		r.rows[1][0] != "admin@acme.com" || r.oids[0] != 20 {
		t.Errorf("multi = %+v", r)
	}
	// psql \dt
	if r := c.query("SELECT n.nspname as \"Schema\",\n  c.relname as \"Name\"\nFROM pg_catalog.pg_class c\nWHERE c.relkind IN ('r','p','')"); len(r.rows) != 2 || r.cols[1] != "Name" {
		t.Errorf("\\dt = %+v", r)
	}
	for sql, want := range map[string]string{
		"select * from secrets":                  "42P01",
		"select pwd from users":                  "42703",
		"DROP TABLE users":                       "42501 permission denied for table users",
		"selec 1":                                "42601",
		"select 1; select * from nope; select 2": "42P01",
	} {
		if r := c.query(sql); !strings.HasPrefix(r.err, want) {
			t.Errorf("%s: err %q", sql, r.err)
		}
	}
	if r := c.query("BEGIN; SET search_path TO public; SHOW server_version; COMMIT"); strings.Join(r.tags, ",") != "BEGIN,SET,SHOW,COMMIT" {
		t.Errorf("tags = %+v", r.tags)
	}
	// the extended protocol is refused until Sync
	c.send('P', []byte("\x00select 1\x00\x00\x00"))
	c.send('B', []byte("\x00\x00\x00\x00\x00\x00\x00\x00"))
	c.send('S', nil)
	if r, got := c.until(); got != 'Z' || !strings.HasPrefix(r.err, "0A000") {
		t.Errorf("extended: %q %+v", got, r)
	}
	c.send('X', nil)

	if u := ev.of(traplog.Use); len(u) != 1 || u[0].TokenID != "db" || u[0].Username != "shop_app" || u[0].Protocol != "postgres" {
		t.Errorf("use = %+v", u)
	}
	ex := ev.of(traplog.Exfiltrate)
	if len(ex) != 2 || ex[0].Path != "users" || ex[1].Path != "users" { // count(*) reads no rows out
		t.Errorf("exfiltrate = %+v", ex)
	}
	if cmds := ev.of(traplog.Command); len(cmds) < 10 || cmds[0].Username != "shop_app" {
		t.Errorf("commands = %+v", cmds)
	}
}

func TestFaithfulDeniesOtherLogins(t *testing.T) {
	rt, ev := start(t, "faithful", "db")
	for _, l := range [][3]string{
		{"shop_app", "shop", "wrong"},
		{"app", "app", "old-pw"}, // planted, but not the bound token
		{"postgres", "shop", "Pl4nted-pw"},
	} {
		if _, r, got := connect(t, rt.addr, l[0], l[1], l[2]); got != 'E' || !strings.HasPrefix(r.err, "28P01 password authentication failed") {
			t.Errorf("%v: %q %s", l, got, r.err)
		}
	}
	if _, r, got := connect(t, rt.addr, "shop_app", "prod", "Pl4nted-pw"); got != 'E' || r.err != `3D000 database "prod" does not exist` {
		t.Errorf("other database: %q %s", got, r.err)
	}
	if a, u := ev.of(traplog.Auth), ev.of(traplog.Use); len(a) != 1 || len(u) != 3 || u[0].TokenID != "old" {
		t.Errorf("auth = %+v, use = %+v", a, u)
	}
}

func TestFaithfulUnboundAcceptsAnyPlanted(t *testing.T) {
	rt, _ := start(t, "faithful", "")
	if _, r, got := connect(t, rt.addr, "app", "app", "old-pw"); got != 'Z' {
		t.Errorf("login: %q %s", got, r.err)
	}
}

func TestGenericDeniesPlantedLogin(t *testing.T) {
	rt, ev := start(t, "generic", "db")
	if _, r, got := connect(t, rt.addr, "shop_app", "shop", "Pl4nted-pw"); got != 'E' || !strings.HasPrefix(r.err, "28P01") {
		t.Errorf("login: %q %s", got, r.err)
	}
	if u := ev.of(traplog.Use); len(u) != 1 || u[0].TokenID != "db" || u[0].Mode != "generic" {
		t.Errorf("use = %+v", u)
	}
}

func TestRefused(t *testing.T) {
	rt, ev := start(t, "refused", "db")
	c, err := net.Dial("tcp", rt.addr)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_ = c.SetReadDeadline(time.Now().Add(time.Second))
	if n, err := c.Read(make([]byte, 64)); n != 0 || err == nil {
		t.Errorf("refused answered %d bytes, %v", n, err)
	}
	for end := time.Now().Add(time.Second); len(ev.of(traplog.Connect)) == 0 && time.Now().Before(end); {
		time.Sleep(5 * time.Millisecond)
	}
	if len(ev.of(traplog.Connect)) != 1 || len(ev.of(traplog.Auth)) != 0 {
		t.Errorf("events = %+v", ev.ev)
	}
}

func TestBuildRejects(t *testing.T) {
	for name, c := range map[string]struct {
		bind string
		in   facts.Facts
		want string
	}{
		"aws bind":         {"creds", in("faithful"), "not db-credentials"},
		"bad mode":         {"db", in("max"), "unknown network realism"},
		"nothing to login": {"", facts.Facts{master.RealismKey: "faithful", facts.RunSeed: "1"}, "no db-credentials"},
	} {
		l, _ := New(assemble.LayerSpec{Kind: Kind, ID: "pg", Bind: c.bind})
		if _, err := l.Build(context.Background(), c.in); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func atoi(s string) int { n, _ := strconv.Atoi(s); return n }
