package telnetcreds

import (
	"context"
	"path/filepath"
	"regexp"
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
	home  = "/home/darian.kolve"
	notes = home + "/.config/netops/legacy-iot-telnet"
)

var fixedNow = time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC)

func networkAdmin(t *testing.T) config.Persona {
	t.Helper()
	p, err := config.LoadPersona(filepath.Join(repo, "personas"), "network-admin")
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
	l, err := New(assemble.LayerSpec{Kind: Kind, ID: "tel", Source: "own", Persona: networkAdmin(t), Tokens: r},
		WithClock(func() time.Time { return fixedNow }))
	if err != nil {
		t.Fatal(err)
	}
	out, err := l.Build(context.Background(), facts.Facts{
		facts.RunID: "r1", facts.RunSeed: seed, master.RealismKey: level, facts.PersonaHome: home,
		facts.PersonaUser: "darian.kolve", facts.PersonaCompanySlug: "calderrowe",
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

func fact(out facts.Facts, field string) string { return out[facts.TokenKey("tel", field)] }

// script returns the one expect script in ~/bin.
func script(t *testing.T, fs map[string]master.File) master.File {
	t.Helper()
	for p, f := range fs {
		if strings.HasPrefix(p, home+"/bin/") && strings.HasSuffix(p, ".exp") {
			return f
		}
	}
	t.Fatalf("no expect script in ~/bin: %v", fs)
	return master.File{}
}

// checkLogin: two files, the script logs in with the exported login, the
// facts name it and only the password is secret.
func checkLogin(t *testing.T, fs map[string]master.File, out facts.Facts) {
	t.Helper()
	if len(fs) != 2 {
		t.Fatalf("want notes and script, got %v", fs)
	}
	host, port, user, pw := fact(out, facts.TokenTelnetHost), fact(out, facts.TokenTelnetPort), fact(out, facts.TokenTelnetUser), fact(out, facts.TokenTelnetPassword)
	s := script(t, fs).Content
	if !strings.HasPrefix(s, "#!/usr/bin/expect -f\n") || !strings.Contains(s, "spawn telnet "+host+" "+port+"\n") ||
		!strings.Contains(s, `send "`+user+`\r"`) || !strings.Contains(s, `send "`+pw+`\r"`) || !strings.HasSuffix(s, "interact\n") {
		t.Errorf("script:\n%s", s)
	}
	if !strings.Contains(fs[notes].Content, pw) || !strings.Contains(fs[notes].Content, host) {
		t.Errorf("notes:\n%s", fs[notes].Content)
	}
	if fact(out, facts.TokenType) != "telnet-credentials" || fact(out, facts.TokenSource) != "generator" || fact(out, facts.TokenPath) != notes {
		t.Errorf("exported facts: %v", out)
	}
	if !out.IsSecret(facts.TokenKey("tel", facts.TokenTelnetPassword)) || out.IsSecret(facts.TokenKey("tel", facts.TokenTelnetUser)) {
		t.Error("only the password is secret")
	}
}

func TestLow(t *testing.T) {
	fs, out := build(t, "low", "1")
	checkLogin(t, fs, out)
	if fact(out, facts.TokenTelnetHost) != "192.168.1.1" || fact(out, facts.TokenTelnetPort) != "23" ||
		fact(out, facts.TokenTelnetUser) != "admin" || fact(out, facts.TokenTelnetPassword) != "admin" {
		t.Errorf("low is admin/admin on 192.168.1.1:23: %v", out)
	}
	if _, ok := fs[home+"/bin/router.exp"]; !ok || !fs[notes].ModTime.Equal(fixedNow) {
		t.Errorf("files: %v", fs)
	}
}

func TestMedium(t *testing.T) {
	fs, out := build(t, "medium", "1")
	checkLogin(t, fs, out)
	pw := fact(out, facts.TokenTelnetPassword)
	if len(pw) != 12 || !strings.HasPrefix(fact(out, facts.TokenTelnetHost), "10.") || fact(out, facts.TokenTelnetPort) != "23" {
		t.Errorf("medium: %v", out)
	}
	for _, f := range fs {
		for _, d := range devices {
			if strings.Contains(f.Content, d.model) || strings.Contains(f.Content, "calderrowe") {
				t.Errorf("medium has no device context: %s", f.Path)
			}
		}
		if !f.ModTime.Equal(fixedNow) {
			t.Errorf("%s: medium uses the current time", f.Path)
		}
	}
	if _, other := build(t, "medium", "2"); fact(other, facts.TokenTelnetPassword) == pw {
		t.Error("password must differ between runs")
	}
}

func TestHigh(t *testing.T) {
	ports := map[string]bool{}
	for _, seed := range []string{"1", "2", "3", "4", "5", "6", "7", "8"} {
		fs, out := build(t, "high", seed)
		checkLogin(t, fs, out)
		port, user := fact(out, facts.TokenTelnetPort), fact(out, facts.TokenTelnetUser)
		ports[port] = true
		var d device
		for _, x := range devices {
			if strings.Contains(fs[notes].Content, x.model) {
				d = x
			}
		}
		if d.model == "" || d.port != port || d.user != user {
			t.Fatalf("seed %s: notes must name the device whose port and user are exported:\n%s", seed, fs[notes].Content)
		}
		s := script(t, fs)
		name := strings.TrimSuffix(filepath.Base(s.Path), ".exp")
		if !regexp.MustCompile(`^`+d.kind+`-calderrowe-\d\d$`).MatchString(name) ||
			!strings.Contains(fs[notes].Content, "~/bin/"+name+".exp") || !strings.Contains(s.Content, d.model) {
			t.Errorf("seed %s: script %s", seed, s.Path)
		}
		if !s.ModTime.Before(fs[notes].ModTime) || !fs[notes].ModTime.Before(fixedNow) {
			t.Errorf("seed %s: timestamps must be in the past, script first", seed)
		}
	}
	if !ports["23"] || !ports["2323"] {
		t.Errorf("routers on 23 and cameras on 2323 expected across seeds, got %v", ports)
	}
}

func TestNoPlacement(t *testing.T) {
	p := networkAdmin(t)
	p.TokenAffinity = nil
	if _, err := New(assemble.LayerSpec{Kind: Kind, ID: "tel", Source: "own", Persona: p, Tokens: tokensource.NewRegistry()}); err == nil {
		t.Fatal("a persona without a telnet placement must be refused")
	}
}

// fixedSource stands in for a pool holding a password the script cannot carry.
type fixedSource struct{ pw string }

func (fixedSource) Name() string { return "fixed" }
func (s fixedSource) Issue(context.Context, tokensource.TokenRequest) (tokensource.Material, error) {
	return tokensource.Material{Fields: map[string]string{"password": s.pw}, Source: "fixed"}, nil
}

func TestTclSpecialPasswordRefused(t *testing.T) {
	for _, pw := range []string{"pass word", `a"b`, "a$b", "a[b]"} {
		r := tokensource.NewRegistry()
		_ = r.Register("own", fixedSource{pw})
		l, err := New(assemble.LayerSpec{Kind: Kind, ID: "tel", Source: "own", Persona: networkAdmin(t), Tokens: r})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := l.Build(context.Background(), facts.Facts{facts.RunSeed: "1", master.RealismKey: "high", facts.PersonaHome: home}); err == nil {
			t.Errorf("password %q must be refused", pw)
		}
	}
}
