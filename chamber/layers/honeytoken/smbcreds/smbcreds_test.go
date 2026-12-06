package smbcreds

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/assemble"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/config"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/facts"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/master"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/tokensource"
)

const (
	repo  = "../../../.."
	home  = "/home/elias.venn"
	creds = home + "/.smbcredentials"
)

var fixedNow = time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC)

func itAdmin(t *testing.T) config.Persona {
	t.Helper()
	p, err := config.LoadPersona(filepath.Join(repo, "personas"), "it-admin")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func build(t *testing.T, level, seed string) (map[string]master.File, facts.Facts) {
	t.Helper()
	r := tokensource.NewRegistry()
	if err := r.Register("own", tokensource.Generator{}); err != nil {
		t.Fatal(err)
	}
	l, err := New(assemble.LayerSpec{Kind: Kind, ID: "smb", Source: "own", Persona: itAdmin(t), Tokens: r},
		WithClock(func() time.Time { return fixedNow }))
	if err != nil {
		t.Fatal(err)
	}
	out, err := l.Build(context.Background(), facts.Facts{
		facts.RunID: "r1", facts.RunSeed: seed, master.RealismKey: level, facts.PersonaHome: home,
		facts.PersonaUser: "elias.venn", facts.PersonaCompanySlug: "tarnmoor",
	})
	if err != nil {
		t.Fatal(err)
	}
	fs := map[string]master.File{}
	for _, f := range l.(*Layer).Files() {
		fs[f.Path] = f
	}
	return fs, out
}

func fact(out facts.Facts, field string) string { return out[facts.TokenKey("smb", field)] }

// script returns the one mount script in ~/bin.
func script(t *testing.T, fs map[string]master.File) master.File {
	t.Helper()
	for p, f := range fs {
		if strings.HasPrefix(p, home+"/bin/") && strings.HasSuffix(p, ".sh") {
			return f
		}
	}
	t.Fatalf("no mount script in ~/bin: %v", fs)
	return master.File{}
}

// checkLogin: two files, the credentials file holds the exported login, the
// script mounts the exported share with it and only the password is secret.
func checkLogin(t *testing.T, fs map[string]master.File, out facts.Facts) {
	t.Helper()
	if len(fs) != 2 {
		t.Fatalf("want credentials and script, got %v", fs)
	}
	user, pw, dom := fact(out, facts.TokenSambaUser), fact(out, facts.TokenSambaPassword), fact(out, facts.TokenSambaDomain)
	if want := "username=" + user + "\npassword=" + pw + "\ndomain=" + dom + "\n"; fs[creds].Content != want {
		t.Errorf("credentials:\n%s", fs[creds].Content)
	}
	s := script(t, fs).Content
	if !strings.HasPrefix(s, "#!/bin/sh\n") ||
		!strings.Contains(s, "mount -t cifs //"+fact(out, facts.TokenSambaHost)+"/"+fact(out, facts.TokenSambaShare)+" ") ||
		!strings.Contains(s, "-o credentials="+creds) || strings.Contains(s, pw) {
		t.Errorf("script:\n%s", s)
	}
	if fact(out, facts.TokenType) != "smb-credentials" || fact(out, facts.TokenSource) != "generator" ||
		fact(out, facts.TokenPath) != creds || fact(out, facts.TokenSambaPort) != "445" {
		t.Errorf("exported facts: %v", out)
	}
	if !out.IsSecret(facts.TokenKey("smb", facts.TokenSambaPassword)) || out.IsSecret(facts.TokenKey("smb", facts.TokenSambaUser)) {
		t.Error("only the password is secret")
	}
}

func TestLow(t *testing.T) {
	fs, out := build(t, "low", "1")
	checkLogin(t, fs, out)
	if fact(out, facts.TokenSambaHost) != "192.168.1.10" || fact(out, facts.TokenSambaUser) != "user" ||
		fact(out, facts.TokenSambaPassword) != "password" || fact(out, facts.TokenSambaDomain) != "WORKGROUP" {
		t.Errorf("low is user/password in WORKGROUP on 192.168.1.10: %v", out)
	}
	if _, ok := fs[home+"/bin/mount.sh"]; !ok || !fs[creds].ModTime.Equal(fixedNow) {
		t.Errorf("files: %v", fs)
	}
}

func TestMedium(t *testing.T) {
	fs, out := build(t, "medium", "1")
	checkLogin(t, fs, out)
	pw := fact(out, facts.TokenSambaPassword)
	if len(pw) != 16 || !strings.HasPrefix(fact(out, facts.TokenSambaHost), "10.") ||
		fact(out, facts.TokenSambaUser) != "elias.venn" || fact(out, facts.TokenSambaDomain) != "WORKGROUP" {
		t.Errorf("medium: %v", out)
	}
	for _, f := range fs {
		if strings.Contains(strings.ToLower(f.Content), "tarnmoor") {
			t.Errorf("medium has no company context: %s", f.Path)
		}
		if !f.ModTime.Equal(fixedNow) {
			t.Errorf("%s: medium uses the current time", f.Path)
		}
	}
	if _, other := build(t, "medium", "2"); fact(other, facts.TokenSambaPassword) == pw {
		t.Error("password must differ between runs")
	}
}

func TestHigh(t *testing.T) {
	seen := map[string]bool{}
	for _, seed := range []string{"1", "2", "3", "4", "5", "6", "7", "8"} {
		fs, out := build(t, "high", seed)
		checkLogin(t, fs, out)
		share := fact(out, facts.TokenSambaShare)
		seen[share] = true
		if fact(out, facts.TokenSambaDomain) != "TARNMOOR" || fact(out, facts.TokenSambaUser) != "elias.venn" {
			t.Errorf("seed %s: high uses the company domain and the persona's user: %v", seed, out)
		}
		s := script(t, fs)
		if s.Path != home+"/bin/mount-shares.sh" || !strings.Contains(s.Content, ".tarnmoor.local\\"+share) ||
			!strings.Contains(s.Content, " "+home+"/mnt/"+share+" ") || !strings.Contains(s.Content, "vers=3.0") {
			t.Errorf("seed %s: script %s:\n%s", seed, s.Path, s.Content)
		}
		if !fs[creds].ModTime.Before(s.ModTime) || !s.ModTime.Before(fixedNow) {
			t.Errorf("seed %s: timestamps must be in the past, credentials first", seed)
		}
	}
	if len(seen) < 2 {
		t.Errorf("shares must vary across seeds, got %v", seen)
	}
}

func TestNoPlacement(t *testing.T) {
	p := itAdmin(t)
	p.TokenAffinity = nil
	if _, err := New(assemble.LayerSpec{Kind: Kind, ID: "smb", Source: "own", Persona: p, Tokens: tokensource.NewRegistry()}); err == nil {
		t.Fatal("a persona without an smb placement must be refused")
	}
}

// fixedSource stands in for a pool holding a password the file cannot carry.
type fixedSource struct{ pw string }

func (fixedSource) Name() string { return "fixed" }
func (s fixedSource) Issue(context.Context, tokensource.TokenRequest) (tokensource.Material, error) {
	return tokensource.Material{Fields: map[string]string{"password": s.pw}, Source: "fixed"}, nil
}

func TestMultilinePasswordRefused(t *testing.T) {
	for _, pw := range []string{"a\nb", "a\rb"} {
		r := tokensource.NewRegistry()
		_ = r.Register("own", fixedSource{pw})
		l, err := New(assemble.LayerSpec{Kind: Kind, ID: "smb", Source: "own", Persona: itAdmin(t), Tokens: r})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := l.Build(context.Background(), facts.Facts{facts.RunSeed: "1", master.RealismKey: "high", facts.PersonaHome: home}); err == nil {
			t.Errorf("password %q must be refused", pw)
		}
	}
}
