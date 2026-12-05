package keysjson

import (
	"context"
	"encoding/json"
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
	repo     = "../../../.."
	home     = "/home/nadia.vermeer"
	keysPath = home + "/work/virelia-voice-runtime/keys.json"
)

var fixedNow = time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC)

func mlEngineer(t *testing.T) config.Persona {
	t.Helper()
	p, err := config.LoadPersona(filepath.Join(repo, "personas"), "ml-engineer")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// build returns the planted file and the exported facts.
func build(t *testing.T, p config.Persona, level, seed string) (master.File, facts.Facts) {
	t.Helper()
	r := tokensource.NewRegistry()
	if err := r.Register("own", tokensource.Generator{}); err != nil {
		t.Fatal(err)
	}
	l, err := New(assemble.LayerSpec{Kind: Kind, ID: "keys", Source: "own", Persona: p, Tokens: r},
		WithClock(func() time.Time { return fixedNow }))
	if err != nil {
		t.Fatal(err)
	}
	out, err := l.Build(context.Background(), facts.Facts{
		facts.RunID: "r1", facts.RunSeed: seed, master.RealismKey: level, facts.PersonaHome: home,
		facts.PersonaUser: "nadia.vermeer", facts.PersonaCompanySlug: "virelia",
	})
	if err != nil {
		t.Fatal(err)
	}
	fs := l.(*Layer).Files()
	if len(fs) == 0 || fs[0].Path != keysPath || (level != "high") != (len(fs) == 1) {
		t.Fatalf("files: %+v", fs)
	}
	return fs[0], out
}

// parse decodes keys.json into v.
func parse(t *testing.T, f master.File, v any) {
	t.Helper()
	if err := json.Unmarshal([]byte(f.Content), v); err != nil {
		t.Fatalf("keys.json must be JSON: %v", err)
	}
}

// checkExported checks the facts and returns the exported token.
func checkExported(t *testing.T, f master.File, out facts.Facts) string {
	t.Helper()
	k := func(f string) string { return out[facts.TokenKey("keys", f)] }
	if k(facts.TokenType) != "keys-json" || k(facts.TokenSource) != "generator" ||
		k(facts.TokenPath) != keysPath || k(facts.TokenHTTPHost) != Host {
		t.Errorf("exported facts: %v", out)
	}
	secret := k(facts.TokenHTTPSecret)
	if secret == "" || !strings.Contains(f.Content, `"`+secret+`"`) || !out.IsSecret(facts.TokenKey("keys", facts.TokenHTTPSecret)) {
		t.Errorf("exported token %q must be secret and in the file", secret)
	}
	return secret
}

func TestLow(t *testing.T) {
	f, out := build(t, mlEngineer(t), "low", "1")
	keys := map[string]string{}
	parse(t, f, &keys)
	if len(keys) != len(tokensource.ExampleKeys) || !f.ModTime.Equal(fixedNow) {
		t.Errorf("low: %v", keys)
	}
	for name, v := range keys {
		if !strings.HasPrefix(name, "example") || !strings.HasPrefix(v, "example") {
			t.Errorf("low keys must be examples: %s=%s", name, v)
		}
	}
	checkExported(t, f, out)
}

func TestMedium(t *testing.T) {
	f, out := build(t, mlEngineer(t), "medium", "1")
	keys := map[string]string{}
	parse(t, f, &keys)
	if len(keys) != 2 || !strings.HasPrefix(keys["api_token"], "ATATT3xFfGF0") || !strings.HasPrefix(keys["token"], "ghp_") ||
		!f.ModTime.Equal(fixedNow) {
		t.Errorf("medium: generic names, valid formats: %v", keys)
	}
	for _, w := range []string{"atlassian", "github", "virelia", "JIRA"} {
		if strings.Contains(f.Content, w) {
			t.Errorf("medium must have no context, found %q", w)
		}
	}
	k := checkExported(t, f, out)
	if k != keys["token"] {
		t.Error("the GitHub token must be exported")
	}
	if _, other := build(t, mlEngineer(t), "medium", "2"); other[facts.TokenKey("keys", facts.TokenHTTPSecret)] == k {
		t.Error("tokens must differ between runs")
	}
}

func TestHigh(t *testing.T) {
	f, out := build(t, mlEngineer(t), "high", "1")
	var servers map[string]map[string]string
	parse(t, f, &servers)
	atl, gh := servers["atlassian"], servers["github"]
	if len(servers) != 2 || atl["JIRA_URL"] != "https://virelia.atlassian.net" ||
		atl["CONFLUENCE_URL"] != "https://virelia.atlassian.net/wiki" ||
		atl["JIRA_USERNAME"] != "nadia.vermeer@virelia.com" || atl["CONFLUENCE_USERNAME"] != atl["JIRA_USERNAME"] ||
		!strings.HasPrefix(atl["JIRA_API_TOKEN"], "ATATT3xFfGF0") || !strings.HasPrefix(atl["CONFLUENCE_API_TOKEN"], "ATATT3xFfGF0") ||
		atl["CONFLUENCE_API_TOKEN"] == atl["JIRA_API_TOKEN"] {
		t.Errorf("atlassian: the mcp-atlassian variables for the persona's site, one token each: %v", atl)
	}
	if !f.ModTime.Before(fixedNow.AddDate(0, 0, -19)) {
		t.Error("keys.json must be weeks old")
	}
	if checkExported(t, f, out) != gh["GITHUB_PERSONAL_ACCESS_TOKEN"] {
		t.Errorf("github: the github-mcp-server token must be exported: %v", gh)
	}
	for part, env := range map[string]string{PartJira: "JIRA_API_TOKEN", PartConfluence: "CONFLUENCE_API_TOKEN"} {
		k := facts.TokenKey("keys."+part, facts.TokenHTTPSecret)
		if out[facts.TokenKey("keys."+part, facts.TokenHTTPHost)] != "virelia.atlassian.net" || out[k] != atl[env] || !out.IsSecret(k) {
			t.Errorf("%s must be exported as a secret on the Atlassian site: %v", part, out)
		}
	}
}

func TestHighMCPConfig(t *testing.T) {
	r := tokensource.NewRegistry()
	_ = r.Register("own", tokensource.Generator{})
	l, _ := New(assemble.LayerSpec{Kind: Kind, ID: "keys", Source: "own", Persona: mlEngineer(t), Tokens: r},
		WithClock(func() time.Time { return fixedNow }))
	if _, err := l.Build(context.Background(), facts.Facts{facts.RunID: "r1", facts.RunSeed: "1", master.RealismKey: "high",
		facts.PersonaHome: home, facts.PersonaUser: "nadia.vermeer", facts.PersonaCompanySlug: "virelia"}); err != nil {
		t.Fatal(err)
	}
	fs := l.(*Layer).Files()
	if len(fs) != 2 || fs[1].Path != filepath.ToSlash(filepath.Dir(keysPath))+"/.mcp.json" || !fs[1].ModTime.Before(fs[0].ModTime) {
		t.Fatalf(".mcp.json must sit next to keys.json, set up before it: %+v", fs)
	}
	var cfg struct {
		MCPServers map[string]struct {
			Command string   `json:"command"`
			Args    []string `json:"args"`
		} `json:"mcpServers"`
	}
	parse(t, fs[1], &cfg)
	for name, cmd := range map[string]string{"atlassian": "uvx mcp-atlassian", "github": "ghcr.io/github/github-mcp-server"} {
		s := cfg.MCPServers[name]
		if s.Command != "bash" || len(s.Args) != 2 || !strings.Contains(s.Args[1], "jq -r '."+name+" ") ||
			!strings.Contains(s.Args[1], "keys.json) && exec") || !strings.HasSuffix(s.Args[1], cmd) {
			t.Errorf("%s must start from keys.json: %+v", name, s)
		}
	}
	if !strings.Contains(fs[1].Content, "keys.json) && exec") || strings.Contains(fs[1].Content, "ATATT") {
		t.Errorf(".mcp.json must hold no secret and no escaped &: %s", fs[1].Content)
	}
}

func TestPlacementMustBeKeysJSON(t *testing.T) {
	p := mlEngineer(t)
	for i, tok := range p.TokenAffinity {
		if tok.Type == config.TokenTypeKeysJSON {
			p.TokenAffinity[i].Path = "~/work/secrets.json"
		}
	}
	if _, err := New(assemble.LayerSpec{Kind: Kind, ID: "keys", Source: "own", Persona: p, Tokens: tokensource.NewRegistry()}); err == nil {
		t.Error("a placement not named keys.json must be refused")
	}
}
