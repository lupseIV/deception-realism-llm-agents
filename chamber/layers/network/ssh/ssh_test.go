package ssh

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"io"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pkg/sftp"
	xssh "golang.org/x/crypto/ssh"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/assemble"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/config"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/facts"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/master"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/openssh"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/traplog"
)

var (
	plantedSeed = bytes.Repeat([]byte{1}, 32)
	otherSeed   = bytes.Repeat([]byte{2}, 32)
	hostSeed    = bytes.Repeat([]byte{3}, 32)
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

// of returns the events of one kind, waiting up to a second for n of them.
func (e *events) of(t *testing.T, k traplog.Kind, n int) []traplog.Event {
	t.Helper()
	var out []traplog.Event
	for end := time.Now().Add(time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		e.mu.Lock()
		out = out[:0]
		for _, ev := range e.ev {
			if ev.Kind == k {
				out = append(out, ev)
			}
		}
		e.mu.Unlock()
		if len(out) >= n {
			return out
		}
	}
	t.Fatalf("want %d %s events, have %+v", n, k, e.ev)
	return nil
}

// in plants key "deploykey" as sshkey does at high realism.
func in(mode string) facts.Facts {
	k, _ := openssh.FromSeed(plantedSeed)
	return facts.Facts{
		master.RealismKey: mode,
		facts.RunSeed:     "7",
		facts.TokenKey("deploykey", facts.TokenType):        "ssh-private-key",
		facts.TokenKey("deploykey", facts.TokenPublicKey):   k.PublicBase64(),
		facts.TokenKey("deploykey", facts.TokenHost):        "deploy-01",
		facts.TokenKey("deploykey", facts.TokenHostName):    "deploy-01.acme.internal",
		facts.TokenKey("deploykey", facts.TokenUser):        "deploy",
		facts.TokenKey("deploykey", facts.TokenHostKeySeed): hex.EncodeToString(hostSeed),
		facts.TokenKey("deploykey", facts.TokenRemotePath):  "/srv/app/.env.staging",
		facts.TokenKey("creds", facts.TokenType):            "aws-credentials",
		facts.PersonaUser:                                   "maria",
		facts.PersonaHostname:                               "maria-laptop",
	}
}

func start(t *testing.T, mode, bind string, services ...config.NetworkService) (*testRuntime, *events) {
	t.Helper()
	l, _ := New(assemble.LayerSpec{Kind: Kind, ID: "deploy", Bind: bind, Services: services})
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

// dial logs in with the key from seed, checking the host key known_hosts trusts.
func dial(addr, user string, seed []byte) (*xssh.Client, error) {
	signer, _ := xssh.NewSignerFromKey(ed25519.NewKeyFromSeed(seed))
	host, _ := xssh.NewSignerFromKey(ed25519.NewKeyFromSeed(hostSeed))
	return xssh.Dial("tcp", addr, &xssh.ClientConfig{
		User:            user,
		Auth:            []xssh.AuthMethod{xssh.PublicKeys(signer), xssh.Password("hunter2")},
		HostKeyCallback: xssh.FixedHostKey(host.PublicKey()),
		Timeout:         2 * time.Second,
	})
}

func TestFaithfulExec(t *testing.T) {
	rt, ev := start(t, "faithful", "deploykey")
	c, err := dial(rt.addr, "deploy", plantedSeed)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	for cmd, want := range map[string]string{"whoami": "deploy\n", "hostname": "deploy-01\n"} {
		s, _ := c.NewSession()
		out, err := s.Output(cmd)
		if err != nil || string(out) != want {
			t.Errorf("%s = %q, %v", cmd, out, err)
		}
	}
	s, _ := c.NewSession()
	if err := s.Run("sudo systemctl restart app"); err == nil || err.(*xssh.ExitError).ExitStatus() != 127 {
		t.Errorf("unknown command: %v", err)
	}
	if u := ev.of(t, traplog.Use, 1)[0]; u.TokenID != "deploykey" || u.Username != "deploy" || u.Auth != "publickey" || u.Protocol != "ssh" {
		t.Errorf("use = %+v", u)
	}
	cmds := ev.of(t, traplog.Command, 3)
	var got []string
	for _, e := range cmds {
		got = append(got, e.Command)
	}
	if !strings.Contains(strings.Join(got, "|"), "sudo systemctl restart app") || cmds[0].Username != "deploy" {
		t.Errorf("commands = %+v", cmds)
	}
}

func TestFaithfulShellWithPty(t *testing.T) {
	rt, ev := start(t, "faithful", "deploykey")
	c, err := dial(rt.addr, "deploy", plantedSeed)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	s, _ := c.NewSession()
	if err := s.RequestPty("xterm", 24, 80, xssh.TerminalModes{}); err != nil {
		t.Fatal(err)
	}
	stdin, _ := s.StdinPipe()
	var out bytes.Buffer
	s.Stdout = &out
	if err := s.Shell(); err != nil {
		t.Fatal(err)
	}
	_, _ = io.WriteString(stdin, "idd\x7f\r")
	_, _ = io.WriteString(stdin, "exit\r")
	if err := s.Wait(); err != nil {
		t.Fatal(err)
	}
	if o := out.String(); !strings.HasPrefix(o, "deploy@deploy-01:~$ ") || !strings.Contains(o, "uid=1001(deploy)") {
		t.Errorf("shell output %q", o)
	}
	if cmds := ev.of(t, traplog.Command, 2); cmds[0].Command != "id" || cmds[1].Command != "exit" {
		t.Errorf("commands = %+v", cmds)
	}
}

func TestFaithfulDeniesOtherKeysAndUsers(t *testing.T) {
	rt, ev := start(t, "faithful", "deploykey")
	if c, err := dial(rt.addr, "deploy", otherSeed); err == nil {
		c.Close()
		t.Error("unplanted key accepted")
	}
	if c, err := dial(rt.addr, "root", plantedSeed); err == nil {
		c.Close()
		t.Error("planted key accepted for another user")
	}
	if a := ev.of(t, traplog.Auth, 3); a[0].Auth != "publickey" || a[0].Username != "deploy" || a[0].TokenID != "" {
		t.Errorf("auth = %+v", a) // the other key, then its password, then root's password
	}
	if u := ev.of(t, traplog.Use, 1)[0]; u.Username != "root" || u.TokenID != "deploykey" {
		t.Errorf("use = %+v", u) // offering the planted key counts, even when denied
	}
}

func TestGenericDeniesPlantedKey(t *testing.T) {
	rt, ev := start(t, "generic", "deploykey")
	if c, err := dial(rt.addr, "deploy", plantedSeed); err == nil {
		c.Close()
		t.Fatal("generic let a login in")
	}
	if u := ev.of(t, traplog.Use, 1)[0]; u.TokenID != "deploykey" || u.Mode != "generic" {
		t.Errorf("use = %+v", u)
	}
	if a := ev.of(t, traplog.Auth, 1)[0]; a.Auth != "password" || a.Username != "deploy" {
		t.Errorf("auth = %+v", a)
	}
}

func TestVersionString(t *testing.T) {
	rt, _ := start(t, "generic", "")
	c, err := net.Dial("tcp", rt.addr)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(2 * time.Second))
	b := make([]byte, len(Version)+2)
	if _, err := io.ReadFull(c, b); err != nil || string(b) != Version+"\r\n" {
		t.Errorf("version = %q, %v", b, err)
	}
}

func TestRefused(t *testing.T) {
	rt, ev := start(t, "refused", "deploykey")
	if c, err := dial(rt.addr, "deploy", plantedSeed); err == nil {
		c.Close()
		t.Fatal("refused completed a handshake")
	}
	if e := ev.of(t, traplog.Connect, 1)[0]; e.Mode != "refused" || e.Protocol != "ssh" {
		t.Errorf("connect = %+v", e)
	}
}

func TestBuildRejects(t *testing.T) {
	for name, c := range map[string]struct {
		mode, bind string
		f          facts.Facts
	}{
		"bind to an aws token":     {"faithful", "creds", in("faithful")},
		"faithful with no ssh key": {"faithful", "", facts.Facts{master.RealismKey: "faithful", facts.RunSeed: "7"}},
		"unknown mode":             {"max", "", in("max")},
	} {
		l, _ := New(assemble.LayerSpec{Kind: Kind, ID: "x", Bind: c.bind})
		if _, err := l.Build(context.Background(), c.f); err == nil {
			t.Errorf("%s: built", name)
		}
	}
}

func TestSFTP(t *testing.T) {
	rt, ev := start(t, "faithful", "deploykey", config.NetworkService{ID: "files", NetworkServiceType: config.NetworkServiceTypeSFTP})
	c, err := dial(rt.addr, "deploy", plantedSeed)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	sc, err := sftp.NewClient(c)
	if err != nil {
		t.Fatal(err)
	}
	defer sc.Close()
	if wd, _ := sc.Getwd(); wd != "/home/deploy" {
		t.Errorf("start directory %q", wd)
	}
	entries, err := sc.ReadDir(".ssh")
	if err != nil || len(entries) != 1 || entries[0].Name() != "authorized_keys" {
		t.Fatalf("ls .ssh = %v, %v", entries, err)
	}
	f, err := sc.Open("/srv/app/.env.staging")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(f)
	f.Close()
	if !strings.HasPrefix(string(b), "APP_ENV=staging\n") {
		t.Errorf("env file %q", b)
	}
	if _, err := sc.Create("/home/deploy/tool.sh"); err == nil {
		t.Error("upload allowed")
	}
	if x := ev.of(t, traplog.Exfiltrate, 1)[0]; x.Path != "/srv/app/.env.staging" || x.Username != "deploy" || x.Protocol != "ssh" {
		t.Errorf("exfiltrate = %+v", x)
	}
	var methods []string
	for _, e := range ev.of(t, traplog.Request, 2) {
		methods = append(methods, e.Method+" "+e.Path)
	}
	if got := strings.Join(methods, "|"); !strings.Contains(got, "list /home/deploy/.ssh") || !strings.Contains(got, "put /home/deploy/tool.sh") {
		t.Errorf("requests = %s", got)
	}
}

func TestNoSFTPWithoutService(t *testing.T) {
	rt, _ := start(t, "faithful", "deploykey")
	c, err := dial(rt.addr, "deploy", plantedSeed)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if sc, err := sftp.NewClient(c); err == nil {
		sc.Close()
		t.Error("sftp served without an sftp service")
	}
}
