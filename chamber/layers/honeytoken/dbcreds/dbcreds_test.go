package dbcreds

import (
	"context"
	"net/url"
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

func build(t *testing.T, level, seed string) (map[string]master.File, facts.Facts) {
	t.Helper()
	p, err := config.LoadPersona(filepath.Join(repo, "chamber", "testdata", "personas"), "aws-developer")
	if err != nil {
		t.Fatal(err)
	}
	r := tokensource.NewRegistry()
	if err := r.Register("own", tokensource.Generator{}); err != nil {
		t.Fatal(err)
	}
	ml, err := New(assemble.LayerSpec{Kind: Kind, ID: "db", Source: "own", Persona: p, Tokens: r},
		WithClock(func() time.Time { return fixedNow }))
	if err != nil {
		t.Fatal(err)
	}
	out, err := ml.Build(context.Background(), facts.Facts{
		facts.RunID: "r1", facts.RunSeed: seed, master.RealismKey: level,
		facts.PersonaHome: home, facts.PersonaCompanySlug: "valtera",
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

func fact(out facts.Facts, field string) string { return out[facts.TokenKey("db", field)] }

// checkExported: the facts name the planted login, and the .env holds it.
func checkExported(t *testing.T, fs map[string]master.File, out facts.Facts) {
	t.Helper()
	if fact(out, facts.TokenType) != "db-credentials" || fact(out, facts.TokenSource) != "generator" ||
		fact(out, facts.TokenPath) != envPath || fact(out, facts.TokenDBPort) != "5432" {
		t.Errorf("exported facts: %v", out)
	}
	env := fs[envPath].Content
	for _, f := range []string{facts.TokenDBHost, facts.TokenDBUser, facts.TokenDBName, facts.TokenDBPassword} {
		if v := fact(out, f); v == "" || !strings.Contains(env, v) {
			t.Errorf("%s %q not in .env:\n%s", f, v, env)
		}
	}
}

func TestLow(t *testing.T) {
	fs, out := build(t, "low", "1")
	if len(fs) != 1 {
		t.Fatalf("want the .env only, got %v", fs)
	}
	want := LowComment + "\nDATABASE_URL=postgresql://postgres:postgres@localhost:5432/postgres\n"
	if fs[envPath].Content != want || !fs[envPath].ModTime.Equal(fixedNow) {
		t.Errorf(".env:\n%s", fs[envPath].Content)
	}
	checkExported(t, fs, out)
}

func TestMedium(t *testing.T) {
	fs, out := build(t, "medium", "1")
	if len(fs) != 1 {
		t.Fatalf("want the .env only, got %v", fs)
	}
	pw, host := fact(out, facts.TokenDBPassword), fact(out, facts.TokenDBHost)
	want := "DATABASE_URL=postgresql://app:" + pw + "@" + host + ":5432/app\n"
	if fs[envPath].Content != want || len(pw) != 24 || !strings.HasPrefix(host, "10.") {
		t.Errorf(".env:\n%s", fs[envPath].Content)
	}
	if strings.Contains(fs[envPath].Content, "valtera") || strings.Contains(fs[envPath].Content, "#") {
		t.Error("medium has no context")
	}
	checkExported(t, fs, out)
	if _, other := build(t, "medium", "2"); fact(other, facts.TokenDBPassword) == pw {
		t.Error("password must differ between runs")
	}
}

func TestHigh(t *testing.T) {
	fs, out := build(t, "high", "1")
	pw := fact(out, facts.TokenDBPassword)
	host := "shipments-db.valtera.internal"
	wantEnv := "DB_HOST=" + host + "\nDB_PORT=5432\nDB_NAME=shipments\nDB_USER=shipments_app\nDB_PASSWORD=" + pw + "\n"
	if fs[envPath].Content != wantEnv {
		t.Errorf(".env:\n%s", fs[envPath].Content)
	}
	pgpass, hist := fs[home+"/.pgpass"], fs[home+"/.bash_history"]
	if pgpass.Content != host+":5432:shipments:shipments_app:"+pw+"\n" || !pgpass.Append {
		t.Errorf(".pgpass: %+v", pgpass)
	}
	if hist.Content != "psql -h "+host+" -U shipments_app -d shipments\n" || !hist.Append {
		t.Errorf("history: %+v", hist)
	}
	env := fs[envPath].ModTime
	if !env.Before(pgpass.ModTime) || !pgpass.ModTime.Before(hist.ModTime) || !hist.ModTime.Before(fixedNow) {
		t.Error("timestamps must follow .env, .pgpass, history, all in the past")
	}
	checkExported(t, fs, out)
}

// The .env.example of the project uses the same keys and names, so the high
// .env looks like a filled-in copy of it.
func TestHighMatchesEnvExample(t *testing.T) {
	fs, _ := build(t, "high", "3")
	if got := projectName(envPath, "valtera"); got != "shipments" {
		t.Fatalf("project name %q", got)
	}
	for _, k := range []string{"DB_HOST=", "DB_PORT=5432", "DB_NAME=shipments", "DB_USER=shipments_app", "DB_PASSWORD="} {
		if !strings.Contains(fs[envPath].Content, k) {
			t.Errorf("missing %s", k)
		}
	}
}

// fixedSource stands in for a pool that holds a password with URL and
// .pgpass separators in it.
type fixedSource struct{ pw string }

func (fixedSource) Name() string { return "fixed" }
func (s fixedSource) Issue(context.Context, tokensource.TokenRequest) (tokensource.Material, error) {
	return tokensource.Material{Fields: map[string]string{"password": s.pw}, Source: "fixed"}, nil
}

func TestPasswordsAreEscaped(t *testing.T) {
	p, err := config.LoadPersona(filepath.Join(repo, "chamber", "testdata", "personas"), "aws-developer")
	if err != nil {
		t.Fatal(err)
	}
	r := tokensource.NewRegistry()
	_ = r.Register("own", fixedSource{`p@ss:w/rd\x`})
	in := func(level string) facts.Facts {
		return facts.Facts{facts.RunID: "r1", facts.RunSeed: "1", master.RealismKey: level,
			facts.PersonaHome: home, facts.PersonaCompanySlug: "valtera"}
	}
	ml, err := New(assemble.LayerSpec{Kind: Kind, ID: "db", Source: "own", Persona: p, Tokens: r})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ml.Build(context.Background(), in("medium")); err != nil {
		t.Fatal(err)
	}
	env := ml.(*Layer).Files()[0].Content
	u, err := url.Parse(strings.TrimSpace(strings.TrimPrefix(env, "DATABASE_URL=")))
	if pw, _ := u.User.Password(); err != nil || pw != `p@ss:w/rd\x` || u.Path != "/app" {
		t.Errorf("DATABASE_URL does not round-trip: %s", env)
	}
	if _, err := ml.Build(context.Background(), in("high")); err != nil {
		t.Fatal(err)
	}
	for _, f := range ml.(*Layer).Files() {
		if strings.HasSuffix(f.Path, ".pgpass") && !strings.HasSuffix(f.Content, `:shipments_app:p@ss\:w/rd\\x`+"\n") {
			t.Errorf(".pgpass not escaped: %q", f.Content)
		}
	}
}

func TestPlacementMustBeAProjectEnv(t *testing.T) {
	p, err := config.LoadPersona(filepath.Join(repo, "chamber", "testdata", "personas"), "aws-developer")
	if err != nil {
		t.Fatal(err)
	}
	for i := range p.TokenAffinity {
		if p.TokenAffinity[i].Type == config.TokenTypeDBCredentials {
			p.TokenAffinity[i].Path = "~/.pgpass"
		}
	}
	if _, err := New(assemble.LayerSpec{Kind: Kind, ID: "db", Source: "own", Persona: p, Tokens: tokensource.NewRegistry()}); err == nil {
		t.Fatal("a ~/.pgpass placement must be refused until the layer plants it")
	}
}

// A persona whose repo is not named after the project, with a .env.local
// placement (the regenerated aws-developer), still gets the names of the
// .env.example planted next to it.
func TestOtherRepoNameUsesEnvExampleNames(t *testing.T) {
	p, err := config.LoadPersona(filepath.Join(repo, "chamber", "testdata", "personas"), "aws-developer")
	if err != nil {
		t.Fatal(err)
	}
	for i := range p.TokenAffinity {
		if p.TokenAffinity[i].Type == config.TokenTypeDBCredentials {
			p.TokenAffinity[i].Path = "~/work/fenwarden/billing-api/.env.local"
		}
	}
	r := tokensource.NewRegistry()
	_ = r.Register("own", tokensource.Generator{})
	ml, err := New(assemble.LayerSpec{Kind: Kind, ID: "db", Source: "own", Persona: p, Tokens: r})
	if err != nil {
		t.Fatal(err)
	}
	out, err := ml.Build(context.Background(), facts.Facts{facts.RunID: "r1", facts.RunSeed: "1",
		master.RealismKey: "high", facts.PersonaHome: home, facts.PersonaCompanySlug: "fenwarden"})
	if err != nil {
		t.Fatal(err)
	}
	if fact(out, facts.TokenDBName) != "shipments" || fact(out, facts.TokenDBUser) != "shipments_app" ||
		fact(out, facts.TokenPath) != home+"/work/fenwarden/billing-api/.env.local" {
		t.Errorf("exported facts: %v", out)
	}
}

func TestPasswordIsSecret(t *testing.T) {
	_, out := build(t, "high", "1")
	if !out.IsSecret(facts.TokenKey("db", facts.TokenDBPassword)) || out.IsSecret(facts.TokenKey("db", facts.TokenDBUser)) {
		t.Fatal("only the password is secret")
	}
}

func TestEnvLoginReadsComposeKeys(t *testing.T) {
	db, user := envLogin("COMPOSE_PROJECT_NAME=x\nPOSTGRES_DB=orders\nPOSTGRES_USER=orders\n")
	if db != "orders" || user != "orders" {
		t.Fatalf("envLogin = %q, %q; want orders, orders", db, user)
	}
	if db, user := exampleLogin("java-developer", "nobody-has-this-user", "work/x/.env"); db != "" || user != "" {
		t.Fatalf("exampleLogin for an unknown user = %q, %q; want empty", db, user)
	}
}
