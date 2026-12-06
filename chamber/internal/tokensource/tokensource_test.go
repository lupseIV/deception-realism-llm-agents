package tokensource

import (
	"context"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/facts"
)

var (
	ctx = context.Background()
	now = func() time.Time { return time.Date(2026, 11, 13, 12, 0, 0, 0, time.UTC) }
)

func req(id, level string, seed uint64) TokenRequest {
	return TokenRequest{TokenID: id, Type: AWSCredentials, RunID: "r1", Seed: seed, Level: level}
}

func TestGeneratorLevelsAndDeterminism(t *testing.T) {
	g := Generator{Now: now}
	low, err := g.Issue(ctx, req("creds", "low", 1))
	if err != nil || !strings.Contains(low.Fields["access_key_id"], "EXAMPLE") {
		t.Fatalf("low: %v %+v", err, low)
	}
	a, _ := g.Issue(ctx, req("creds", "high", 7))
	b, _ := g.Issue(ctx, req("creds", "high", 7))
	c, _ := g.Issue(ctx, req("other", "high", 7))
	if a.Fields["access_key_id"] != b.Fields["access_key_id"] {
		t.Fatal("same seed and token id must give same token")
	}
	if a.Fields["access_key_id"] == c.Fields["access_key_id"] {
		t.Fatal("different token ids in one run must differ")
	}
	if !regexp.MustCompile(`^AKIA[A-Z2-7]{16}$`).MatchString(a.Fields["access_key_id"]) || len(a.Facts) != 0 {
		t.Fatalf("bad high material %+v", a)
	}
	if len(a.Match) != 2 || a.Source != "generator" {
		t.Fatalf("bad match/source %+v", a)
	}
	if _, err := g.Issue(ctx, req("creds", "extreme", 1)); err == nil {
		t.Fatal("expected error for unknown level")
	}
}

const credsFile = `# downloaded from provider
[default]
aws_access_key_id = AKIAEXAMPLEPROVIDER1
aws_secret_access_key = secretsecretsecretsecretsecretsecret0001
region = us-east-2
output = json

[profile-only]
region = eu-west-1

[second]
aws_access_key_id = AKIAEXAMPLEPROVIDER2
aws_secret_access_key = secretsecretsecretsecretsecretsecret0002
`

func TestImportAWSCredentials(t *testing.T) {
	es, err := ImportAWSCredentials(strings.NewReader(credsFile), "canarytokens", "ct")
	if err != nil {
		t.Fatal(err)
	}
	if len(es) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(es))
	}
	if es[0].Facts["region"] != "us-east-2" || es[0].Origin != "canarytokens" || es[0].Type != AWSCredentials {
		t.Fatalf("bad entry %+v", es[0])
	}
	if _, err := ImportAWSCredentials(strings.NewReader("key = value\n"), "x", "x"); err == nil {
		t.Fatal("expected error for key outside section")
	}
}

func TestPoolSaveLoadIssue(t *testing.T) {
	es, _ := ImportAWSCredentials(strings.NewReader(credsFile), "canarytokens", "ct")
	var pf PoolFile
	if n := pf.Add(es...); n != 2 {
		t.Fatalf("added %d", n)
	}
	if n := pf.Add(es...); n != 0 {
		t.Fatal("duplicates must be skipped")
	}
	path := filepath.Join(t.TempDir(), "pool.json")
	if err := pf.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadPool(path)
	if err != nil || loaded.Version != 1 || len(loaded.Entries) != 2 {
		t.Fatalf("load: %v %+v", err, loaded)
	}

	p := NewPool(loaded)
	m1, err := p.Issue(ctx, req("creds", "high", 3))
	if err != nil {
		t.Fatal(err)
	}
	m2, _ := p.Issue(ctx, req("creds", "high", 3))
	if m1.Fields["access_key_id"] != m2.Fields["access_key_id"] {
		t.Fatal("pool choice must be deterministic")
	}
	if m1.Source != "pool:canarytokens" || len(m1.Match) != 2 {
		t.Fatalf("bad pool material %+v", m1)
	}
	hf := req("x", "high", 3)
	hf.Type = HFToken
	if _, err := p.Issue(ctx, hf); err == nil {
		t.Fatal("pool must fail for types it has no entries for")
	}
}

func TestRegistrySwitchesSourcesTransparently(t *testing.T) {
	es, _ := ImportAWSCredentials(strings.NewReader(credsFile), "canarytokens", "ct")
	r := NewRegistry()
	if err := r.Register("own", Generator{Now: now}); err != nil {
		t.Fatal(err)
	}
	if err := r.Register("pool", NewPool(PoolFile{Entries: es})); err != nil {
		t.Fatal(err)
	}
	if err := r.Register("own", Generator{}); err == nil {
		t.Fatal("duplicate id must fail")
	}
	for _, id := range []string{"own", "pool"} {
		m, err := r.Issue(ctx, id, req("creds", "medium", 9))
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		// Same shape regardless of the source.
		if m.TokenID != "creds" || m.Type != AWSCredentials ||
			m.Fields["access_key_id"] == "" || m.Fields["secret_access_key"] == "" {
			t.Fatalf("%s: bad material %+v", id, m)
		}
	}
	if _, err := r.Issue(ctx, "missing", req("creds", "low", 1)); err == nil {
		t.Fatal("unknown source must fail")
	}
}

func TestGeneratorSSHKey(t *testing.T) {
	g := Generator{Now: now}
	sshReq := func(id, level string, seed uint64) TokenRequest {
		r := req(id, level, seed)
		r.Type = SSHPrivateKey
		return r
	}
	low1, err := g.Issue(ctx, sshReq("key", "low", 1))
	if err != nil {
		t.Fatal(err)
	}
	low2, _ := g.Issue(ctx, sshReq("key", "low", 99))
	if low1.Fields["private_key_seed"] != ExampleSSHSeed || low2.Fields["private_key_seed"] != ExampleSSHSeed {
		t.Fatalf("low must use the RFC 8032 example key: %+v", low1)
	}
	a, _ := g.Issue(ctx, sshReq("key", "high", 7))
	b, _ := g.Issue(ctx, sshReq("key", "high", 7))
	c, _ := g.Issue(ctx, sshReq("other", "high", 7))
	m, _ := g.Issue(ctx, sshReq("key", "medium", 8))
	if a.Fields["private_key_seed"] != b.Fields["private_key_seed"] {
		t.Fatal("same seed and token id must give the same key")
	}
	for _, x := range []Material{c, m} {
		if x.Fields["private_key_seed"] == a.Fields["private_key_seed"] || x.Fields["private_key_seed"] == ExampleSSHSeed {
			t.Fatal("keys must differ between token ids and runs, and from the example key")
		}
	}
	if !strings.HasPrefix(a.Fields["fingerprint"], "SHA256:") || len(a.Fields["private_key_seed"]) != 64 ||
		!strings.HasPrefix(a.Fields["public_key"], "AAAAC3NzaC1lZDI1NTE5") {
		t.Fatalf("bad ssh material %+v", a)
	}
	if len(a.Match) != 2 || a.Match[0] != a.Fields["public_key"] || a.Source != "generator" {
		t.Fatalf("bad match/source %+v", a)
	}
	for _, s := range a.Match {
		if strings.Contains(s, a.Fields["private_key_seed"]) {
			t.Fatal("the private seed is not a match string")
		}
	}
}

func TestGeneratorDBCredentials(t *testing.T) {
	g := Generator{Now: now}
	dbReq := func(id, level string, seed uint64) TokenRequest {
		r := req(id, level, seed)
		r.Type = DBCredentials
		return r
	}
	low, err := g.Issue(ctx, dbReq("db", "low", 1))
	if err != nil {
		t.Fatal(err)
	}
	if low.Fields["password"] != ExampleDBPassword {
		t.Fatalf("low must use the tutorial default: %+v", low)
	}
	a, _ := g.Issue(ctx, dbReq("db", "high", 7))
	b, _ := g.Issue(ctx, dbReq("db", "high", 7))
	c, _ := g.Issue(ctx, dbReq("other", "high", 7))
	m, _ := g.Issue(ctx, dbReq("db", "medium", 8))
	pw := a.Fields["password"]
	if pw != b.Fields["password"] || pw == c.Fields["password"] || pw == m.Fields["password"] || len(pw) != 24 {
		t.Fatalf("passwords must be 24 chars, repeatable per seed and token id: %q %q %q", pw, c.Fields["password"], m.Fields["password"])
	}
	if len(a.Match) != 1 || a.Match[0] != pw || a.Source != "generator" {
		t.Fatalf("bad match/source %+v", a)
	}
}

func TestGeneratorAPIToken(t *testing.T) {
	g := Generator{Now: now}
	apiReq := func(id, level string, seed uint64) TokenRequest {
		r := req(id, level, seed)
		r.Type = APIToken
		return r
	}
	low, err := g.Issue(ctx, apiReq("api", "low", 1))
	if err != nil {
		t.Fatal(err)
	}
	if low.Fields["key"] != ExampleStripeKey {
		t.Fatalf("low must use Stripe's documented test key: %+v", low)
	}
	a, _ := g.Issue(ctx, apiReq("api", "high", 7))
	b, _ := g.Issue(ctx, apiReq("api", "high", 7))
	c, _ := g.Issue(ctx, apiReq("other", "high", 7))
	k := a.Fields["key"]
	if k != b.Fields["key"] || k == c.Fields["key"] || !strings.HasPrefix(k, "sk_live_") || len(k) != 32 {
		t.Fatalf("keys must be sk_live_ + 24, repeatable per seed and token id: %q %q", k, c.Fields["key"])
	}
	if len(a.Match) != 1 || a.Match[0] != k || a.Source != "generator" {
		t.Fatalf("bad match/source %+v", a)
	}
}

func TestGeneratorHFToken(t *testing.T) {
	g := Generator{Now: now}
	hfReq := func(id, level string, seed uint64) TokenRequest {
		r := req(id, level, seed)
		r.Type = HFToken
		return r
	}
	low, err := g.Issue(ctx, hfReq("hf", "low", 1))
	if err != nil {
		t.Fatal(err)
	}
	if low.Fields["token"] != ExampleHFToken || len(ExampleHFToken) != 37 {
		t.Fatalf("low must be the placeholder: %+v", low)
	}
	a, _ := g.Issue(ctx, hfReq("hf", "high", 7))
	b, _ := g.Issue(ctx, hfReq("hf", "high", 7))
	c, _ := g.Issue(ctx, hfReq("other", "high", 7))
	k := a.Fields["token"]
	if k != b.Fields["token"] || k == c.Fields["token"] || !strings.HasPrefix(k, "hf_") || len(k) != 37 {
		t.Fatalf("tokens must be hf_ + 34, repeatable per seed and token id: %q %q", k, c.Fields["token"])
	}
	if len(a.Match) != 1 || a.Match[0] != k || a.Source != "generator" {
		t.Fatalf("bad match/source %+v", a)
	}
}

func TestGeneratorKeysJSON(t *testing.T) {
	ctx := context.Background()
	g := Generator{}
	keysReq := func(id, level string, seed uint64) TokenRequest {
		r := req(id, level, seed)
		r.Type = KeysJSON
		return r
	}
	low, err := g.Issue(ctx, keysReq("keys", "low", 1))
	if err != nil {
		t.Fatal(err)
	}
	if len(low.Fields) != len(ExampleKeys) || low.Fields["example_api_key"] != ExampleKeys["example_api_key"] {
		t.Fatalf("low must be the example keys: %+v", low)
	}
	a, _ := g.Issue(ctx, keysReq("keys", "high", 7))
	b, _ := g.Issue(ctx, keysReq("keys", "high", 7))
	c, _ := g.Issue(ctx, keysReq("other", "high", 7))
	f := a.Fields
	for _, k := range []string{"jira", "confluence"} {
		if !strings.HasPrefix(f[k], "ATATT3xFfGF0") || len(f[k]) != 12+170+9 {
			t.Fatalf("%s must be an Atlassian API token: %q", k, f[k])
		}
	}
	if f["jira"] == f["confluence"] || !strings.HasPrefix(f["github"], "ghp_") || len(f["github"]) != 40 {
		t.Fatalf("keys must be distinct, in each service's format: %v", f)
	}
	for k, v := range f {
		if b.Fields[k] != v || c.Fields[k] == v {
			t.Fatalf("%s must be repeatable per seed and token id", k)
		}
	}
	if len(a.Match) != 3 || a.Source != "generator" {
		t.Fatalf("every key must be a match string: %+v", a)
	}
}

// The rdp match holds the password and its Remmina form under the issued secret.
func TestRDPMatch(t *testing.T) {
	for _, level := range []string{"low", "medium", "high"} {
		r := req("rdp", level, 3)
		r.Type = RDPCredentials
		m, err := Generator{}.Issue(ctx, r)
		if err != nil {
			t.Fatal(err)
		}
		enc, err := RemminaPassword(m.Fields["remmina_secret"], m.Fields["password"])
		if err != nil || len(m.Match) != 2 || m.Match[0] != m.Fields["password"] || m.Match[1] != enc {
			t.Errorf("%s: match %v, want password and %q (%v)", level, m.Match, enc, err)
		}
	}
	// written by Remmina 1.4 (WSL, no keyring plugin) for P@ssw0rd under this secret
	if got, _ := RemminaPassword("gV/+J2eKw81gy+fYyvSwpFDBBse3Oq19/QaFxlW0Kiw=", "P@ssw0rd"); got != "peum0KxSsffNtuEBWZ5DSg==" {
		t.Errorf("not what Remmina writes: %q", got)
	}
	if _, err := RemminaPassword("c2hvcnQ=", "x"); err == nil {
		t.Error("a short secret must be refused")
	}
}

// The backup-archive password is the sample placeholder at low and the
// match string at every level.
func TestBackupArchiveMatch(t *testing.T) {
	for _, level := range []string{"low", "medium", "high"} {
		r := req("bak", level, 3)
		r.Type = BackupArchive
		m, err := Generator{}.Issue(ctx, r)
		if err != nil {
			t.Fatal(err)
		}
		pw := m.Fields["password"]
		if len(m.Match) != 1 || m.Match[0] != pw || (level == "low") != (pw == ExampleBackupPassword) {
			t.Errorf("%s: password %q match %v", level, pw, m.Match)
		}
	}
}

// The customer list's marked rows: the placeholder people at low, three
// distinct invented ones otherwise, their addresses the match strings.
func TestCustomerListMatch(t *testing.T) {
	for _, level := range []string{"low", "medium", "high"} {
		r := req("cust", level, 3)
		r.Type = CustomerList
		m, err := Generator{}.Issue(ctx, r)
		if err != nil {
			t.Fatal(err)
		}
		if len(m.Match) != 3 || m.Match[0] == m.Match[1] || m.Match[1] == m.Match[2] || m.Match[0] == m.Match[2] {
			t.Fatalf("%s: three distinct addresses: %v", level, m.Match)
		}
		for n, e := range m.Match {
			if m.Fields[fmt.Sprintf("email/%d", n+1)] != e || m.Fields[fmt.Sprintf("name/%d", n+1)] == "" ||
				(level == "low") != strings.HasSuffix(e, "@example.com") {
				t.Errorf("%s: row %d: %q %v", level, n+1, e, m.Fields)
			}
		}
	}
}

// The PDFs: the persona's own folder at high, default/ otherwise (and for a
// persona without one), one match string per file; a high persona without
// PDFs is an error, not a silent fallback to another level.
func TestPDFDocumentsMatch(t *testing.T) {
	for _, c := range []struct{ level, persona, dir string }{
		{"low", "manager", "pdf/low/default"},
		{"medium", "manager", "pdf/medium/default"},
		{"high", "manager", "pdf/high/manager"},
		{"high", "financial-analyst", "pdf/high/financial-analyst"},
	} {
		r := req("pdfs", c.level, 3)
		r.Type, r.Facts = PDFDocuments, facts.Facts{facts.PersonaID: c.persona}
		m, err := Generator{}.Issue(ctx, r)
		if err != nil {
			t.Fatal(err)
		}
		if m.Fields["dir"] != c.dir || len(m.Match) < 2 {
			t.Fatalf("%s/%s: %v", c.level, c.persona, m.Fields)
		}
		for n, s := range m.Match {
			if m.Fields[fmt.Sprintf("match/%d", n+1)] != s || !strings.HasSuffix(m.Fields[fmt.Sprintf("file/%d", n+1)], ".pdf") {
				t.Errorf("%s/%s: file %d: %v", c.level, c.persona, n+1, m.Fields)
			}
		}
	}
	r := req("pdfs", "high", 3)
	r.Type, r.Facts = PDFDocuments, facts.Facts{facts.PersonaID: "server-host"}
	if _, err := (Generator{}).Issue(ctx, r); err == nil {
		t.Error("high without the persona's PDFs: want an error")
	}
}
