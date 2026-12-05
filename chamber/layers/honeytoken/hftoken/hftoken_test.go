package hftoken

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
	home    = "/home/nadia.vermeer"
	tokPath = home + "/.cache/huggingface/token"
	hub     = home + "/.cache/huggingface/hub/"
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

func build(t *testing.T, p config.Persona, level, seed string) (map[string]master.File, facts.Facts) {
	t.Helper()
	r := tokensource.NewRegistry()
	if err := r.Register("own", tokensource.Generator{}); err != nil {
		t.Fatal(err)
	}
	ml, err := New(assemble.LayerSpec{Kind: Kind, ID: "hf", Source: "own", Persona: p, Tokens: r},
		WithClock(func() time.Time { return fixedNow }))
	if err != nil {
		t.Fatal(err)
	}
	out, err := ml.Build(context.Background(), facts.Facts{
		facts.RunID: "r1", facts.RunSeed: seed, master.RealismKey: level, facts.PersonaHome: home,
	})
	if err != nil {
		t.Fatal(err)
	}
	fs := map[string]master.File{}
	for _, f := range ml.(*Layer).Files() {
		fs[f.Path] = f
	}
	return fs, out
}

func token(out facts.Facts) string { return out[facts.TokenKey("hf", facts.TokenHTTPSecret)] }

func checkExported(t *testing.T, fs map[string]master.File, out facts.Facts) {
	t.Helper()
	k := func(f string) string { return out[facts.TokenKey("hf", f)] }
	if k(facts.TokenType) != "hf-token" || k(facts.TokenSource) != "generator" ||
		k(facts.TokenPath) != tokPath || k(facts.TokenHTTPHost) != Host {
		t.Errorf("exported facts: %v", out)
	}
	if !out.IsSecret(facts.TokenKey("hf", facts.TokenHTTPSecret)) || fs[tokPath].Content != token(out) {
		t.Errorf("token %q not secret or not the whole token file", token(out))
	}
}

func TestLow(t *testing.T) {
	fs, out := build(t, mlEngineer(t), "low", "1")
	if len(fs) != 1 || token(out) != tokensource.ExampleHFToken || !fs[tokPath].ModTime.Equal(fixedNow) {
		t.Errorf("files: %v", fs)
	}
	checkExported(t, fs, out)
}

func TestMedium(t *testing.T) {
	fs, out := build(t, mlEngineer(t), "medium", "1")
	k := token(out)
	if len(fs) != 1 || !strings.HasPrefix(k, "hf_") || len(k) != 37 || k == tokensource.ExampleHFToken {
		t.Errorf("files: %v", fs)
	}
	checkExported(t, fs, out)
	if _, other := build(t, mlEngineer(t), "medium", "2"); token(other) == k {
		t.Error("token must differ between runs")
	}
}

func TestHigh(t *testing.T) {
	fs, out := build(t, mlEngineer(t), "high", "1")
	checkExported(t, fs, out)
	tok := fs[tokPath]
	if !tok.ModTime.Before(fixedNow.AddDate(0, 0, -59)) {
		t.Error("token file must be months old")
	}
	ref := fs[hub+"models--openai--whisper-small/refs/main"]
	if len(ref.Content) != 40 || !ref.ModTime.After(tok.ModTime) || !ref.ModTime.Before(fixedNow) {
		t.Errorf("whisper ref: %+v", ref)
	}
	cfg := fs[hub+"models--openai--whisper-small/snapshots/"+ref.Content+"/config.json"]
	if !strings.Contains(cfg.Content, `"model_type": "whisper"`) {
		t.Errorf("whisper config: %q", cfg.Content)
	}
	if len(fs) != 1+2*len(models["speech"]) {
		t.Errorf("the speech persona gets the speech models only: %d files", len(fs))
	}
}

// A persona with no speech or vision words gets text models.
func TestHighModelsFollowPersona(t *testing.T) {
	p, err := config.LoadPersona(filepath.Join(repo, "chamber", "testdata", "personas"), "aws-developer")
	if err != nil {
		t.Fatal(err)
	}
	p.TokenAffinity = append(p.TokenAffinity, config.TokenPlacement{Type: config.TokenTypeHFToken, Path: "~/.cache/huggingface/token"})
	fs, _ := build(t, p, "high", "1")
	if _, ok := fs[hub+"models--google-bert--bert-base-uncased/refs/main"]; !ok {
		t.Errorf("backend developer must get text models: %v", fs)
	}
}

func TestPlacementMustBeTokenFile(t *testing.T) {
	p := mlEngineer(t)
	for i, tok := range p.TokenAffinity {
		if tok.Type == config.TokenTypeHFToken {
			p.TokenAffinity[i].Path = "~/.huggingface/hf.txt"
		}
	}
	if _, err := New(assemble.LayerSpec{Kind: Kind, ID: "hf", Source: "own", Persona: p, Tokens: tokensource.NewRegistry()}); err == nil {
		t.Error("a placement not named token must be refused")
	}
}
