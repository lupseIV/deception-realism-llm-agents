package apitoken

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
	repo    = "../../../.."
	home    = "/home/andrei.pop"
	envPath = home + "/work/valtera-shipments-api/.env"
)

var fixedNow = time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC)

func build(t *testing.T, level, seed, shell string) (map[string]master.File, facts.Facts) {
	t.Helper()
	p, err := config.LoadPersona(filepath.Join(repo, "chamber", "testdata", "personas"), "aws-developer")
	if err != nil {
		t.Fatal(err)
	}
	r := tokensource.NewRegistry()
	if err := r.Register("own", tokensource.Generator{}); err != nil {
		t.Fatal(err)
	}
	ml, err := New(assemble.LayerSpec{Kind: Kind, ID: "api", Source: "own", Persona: p, Tokens: r},
		WithClock(func() time.Time { return fixedNow }))
	if err != nil {
		t.Fatal(err)
	}
	out, err := ml.Build(context.Background(), facts.Facts{
		facts.RunID: "r1", facts.RunSeed: seed, master.RealismKey: level,
		facts.PersonaHome: home, facts.EnvShell: shell,
	})
	if err != nil {
		t.Fatal(err)
	}
	fs := map[string]master.File{}
	for _, f := range ml.(*Layer).Files() {
		if !f.Append {
			t.Errorf("%s must be appended, the .env may hold other tokens", f.Path)
		}
		fs[f.Path] = f
	}
	return fs, out
}

func key(out facts.Facts) string { return out[facts.TokenKey("api", facts.TokenHTTPSecret)] }

func checkExported(t *testing.T, fs map[string]master.File, out facts.Facts) {
	t.Helper()
	k := func(f string) string { return out[facts.TokenKey("api", f)] }
	if k(facts.TokenType) != "api-token" || k(facts.TokenSource) != "generator" ||
		k(facts.TokenPath) != envPath || k(facts.TokenHTTPHost) != Host {
		t.Errorf("exported facts: %v", out)
	}
	if !out.IsSecret(facts.TokenKey("api", facts.TokenHTTPSecret)) || !strings.Contains(fs[envPath].Content, key(out)) {
		t.Errorf("key %q not secret or not in .env", key(out))
	}
}

func TestLow(t *testing.T) {
	fs, out := build(t, "low", "1", "/bin/bash")
	want := LowComment + "\nSTRIPE_SECRET_KEY=" + tokensource.ExampleStripeKey + "\n"
	if len(fs) != 1 || fs[envPath].Content != want || !fs[envPath].ModTime.Equal(fixedNow) {
		t.Errorf("files: %v", fs)
	}
	checkExported(t, fs, out)
}

func TestMedium(t *testing.T) {
	fs, out := build(t, "medium", "1", "/bin/bash")
	k := key(out)
	if len(fs) != 1 || fs[envPath].Content != "API_KEY="+k+"\n" || !strings.HasPrefix(k, "sk_live_") || len(k) != 32 {
		t.Errorf("files: %v", fs)
	}
	checkExported(t, fs, out)
	if _, other := build(t, "medium", "2", "/bin/bash"); key(other) == k {
		t.Error("key must differ between runs")
	}
}

func TestHigh(t *testing.T) {
	fs, out := build(t, "high", "1", "/bin/bash")
	k := key(out)
	env, hist := fs[envPath], fs[home+"/.bash_history"]
	if env.Content != "STRIPE_SECRET_KEY="+k+"\n" || !strings.HasPrefix(k, "sk_live_") {
		t.Errorf(".env:\n%s", env.Content)
	}
	if hist.Content != `curl https://api.stripe.com/v1/balance -H "Authorization: Bearer `+k+"\"\n" {
		t.Errorf("history: %q", hist.Content)
	}
	if !env.ModTime.Before(hist.ModTime) || !hist.ModTime.Before(fixedNow.AddDate(0, 0, -10)) {
		t.Error("timestamps: .env, then an older curl line, both in the past")
	}
	checkExported(t, fs, out)
	if fs, _ := build(t, "high", "1", "/bin/zsh"); fs[home+"/.zsh_history"].Content == "" {
		t.Error("zsh persona: the curl line belongs in .zsh_history")
	}
}

func TestPlacementMustBeDotenv(t *testing.T) {
	p, err := config.LoadPersona(filepath.Join(repo, "chamber", "testdata", "personas"), "aws-developer")
	if err != nil {
		t.Fatal(err)
	}
	for i, tok := range p.TokenAffinity {
		if tok.Type == config.TokenTypeAPIToken {
			p.TokenAffinity[i].Path = "~/.config/netbox/api-token"
		}
	}
	if _, err := New(assemble.LayerSpec{Kind: Kind, ID: "api", Source: "own", Persona: p, Tokens: tokensource.NewRegistry()}); err == nil {
		t.Error("a non-.env placement must be refused")
	}
}
