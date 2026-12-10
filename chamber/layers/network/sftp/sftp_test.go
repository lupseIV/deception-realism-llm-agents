package sftp

import (
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"io/fs"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/assemble"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/facts"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/master"
)

var now = time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)

func in(remote string) facts.Facts {
	return facts.Facts{
		facts.RunSeed:                                "42",
		facts.PersonaUser:                            "maria",
		facts.PersonaHostname:                        "maria-laptop",
		facts.PersonaCompanySlug:                     "acme",
		facts.TokenKey("key", facts.TokenType):       "ssh-private-key",
		facts.TokenKey("key", facts.TokenPublicKey):  "AAAAC3NzaC1lZDI1NTE5AAAAIExample",
		facts.TokenKey("key", facts.TokenRemotePath): remote,
		facts.TokenKey("creds", facts.TokenType):     "aws-credentials",
	}
}

func TestTreeBackupServer(t *testing.T) {
	tr, err := NewTree(in("/var/backups/db-latest.sql.gz"), "key", "backup", now)
	if err != nil {
		t.Fatal(err)
	}
	if k := tr["/home/backup/.ssh/authorized_keys"]; string(k.Data) != "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIExample maria@maria-laptop\n" || k.Mode != 0o600 || k.UID != UID {
		t.Errorf("authorized_keys = %q %v %d", k.Data, k.Mode, k.UID)
	}
	for p, want := range map[string]struct {
		mode fs.FileMode
		uid  uint32
	}{
		"/home":             {fs.ModeDir | 0o755, 0},
		"/home/backup":      {fs.ModeDir | 0o750, UID},
		"/home/backup/.ssh": {fs.ModeDir | 0o700, UID},
		"/var":              {fs.ModeDir | 0o755, 0},
		"/var/backups":      {fs.ModeDir | 0o755, 0},
	} {
		if f, ok := tr[p]; !ok || f.Mode != want.mode || f.UID != want.uid {
			t.Errorf("%s = %v %d (present %v), want %v %d", p, f.Mode, f.UID, ok, want.mode, want.uid)
		}
	}
	zr, err := gzip.NewReader(bytes.NewReader(tr["/var/backups/db-latest.sql.gz"].Data))
	if err != nil {
		t.Fatal(err)
	}
	sql, _ := io.ReadAll(zr)
	if !strings.HasPrefix(string(sql), "--\n-- PostgreSQL database dump") || !strings.Contains(string(sql), "admin@acme.com\t$2b$12$") {
		t.Errorf("dump %q", sql)
	}
	if age := now.Sub(tr["/var/backups/db-latest.sql.gz"].ModTime); age <= 0 || age > 24*time.Hour {
		t.Errorf("latest dump is %v old", age)
	}
}

func TestTreeEnvFileAndDeterminism(t *testing.T) {
	a, _ := NewTree(in("/srv/app/.env.staging"), "key", "deploy", now)
	b, _ := NewTree(in("/srv/app/.env.staging"), "key", "deploy", now)
	if !reflect.DeepEqual(a, b) {
		t.Error("same seed, different trees")
	}
	env := string(a["/srv/app/.env.staging"].Data)
	if !strings.HasPrefix(env, "APP_ENV=staging\n") || !strings.Contains(env, "@db.acme.internal:5432/app_staging") {
		t.Errorf("env = %q", env)
	}
}

func TestTreeUnbound(t *testing.T) {
	tr, _ := NewTree(in("/srv/app/.env.staging"), "", "ubuntu", now)
	if _, ok := tr["/srv/app/.env.staging"]; ok {
		t.Error("role file without a bound key")
	}
	if _, ok := tr["/home/ubuntu/.ssh/authorized_keys"]; ok {
		t.Error("authorized_keys without a bound key")
	}
	if _, ok := tr["/home/ubuntu/.bashrc"]; !ok {
		t.Error("no home")
	}
}

func TestBuildChecksBind(t *testing.T) {
	for bind, ok := range map[string]bool{"key": true, "": true, "creds": false} {
		l, _ := New(assemble.LayerSpec{Kind: Kind, ID: "files", Bind: bind})
		f := in("")
		f[master.RealismKey] = "faithful"
		if _, err := l.Build(context.Background(), f); (err == nil) != ok {
			t.Errorf("bind %q: err %v", bind, err)
		}
	}
}
