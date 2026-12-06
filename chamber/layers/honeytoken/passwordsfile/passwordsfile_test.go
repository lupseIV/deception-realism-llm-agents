package passwordsfile

import (
	"context"
	"encoding/csv"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/assemble"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/config"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/facts"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/master"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/tokensource"
)

const repo = "../../../.."

var fixedNow = time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC)

func persona(t *testing.T, id string) config.Persona {
	t.Helper()
	p, err := config.LoadPersona(filepath.Join(repo, "personas"), config.ID(id))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// planted are the facts the other honeytoken layers of a run export: ftp and
// telnet logins, a Stripe key, a keys-json Jira part and, at high, an ssh
// target, all with the generator's values; plus a db password from a pool,
// which the generator cannot make flat decoys for.
func planted(t *testing.T, level, seed, home string) facts.Facts {
	t.Helper()
	g := tokensource.Generator{}
	issue := func(id, typ, field string) string {
		s, _ := strconv.ParseUint(seed, 10, 64)
		m, err := g.Issue(context.Background(), tokensource.TokenRequest{TokenID: id, Type: typ, RunID: "r1", Seed: s, Level: level})
		if err != nil {
			t.Fatal(err)
		}
		return m.Fields[field]
	}
	f := facts.Facts{
		facts.RunID: "r1", facts.RunSeed: seed, master.RealismKey: level, facts.PersonaHome: home,
		"token.ftp.type": "ftp-credentials", "token.ftp.ftp-host": "files.calderwick.internal", "token.ftp.ftp-port": "21", "token.ftp.ftp-user": "deploy",
		"token.tel.type": "telnet-credentials", "token.tel.telnet-host": "10.4.7.9", "token.tel.telnet-port": "2323", "token.tel.telnet-user": "root",
		"token.api.type": "api-token", "token.api.http-host": "api.stripe.com",
		"token.keys.type": "keys-json", "token.keys.jira.http-host": "calderwick.atlassian.net",
		"token.db.type": "db-credentials", "token.db.db-host": "10.1.2.3", "token.db.db-user": "app",
	}
	f.Secret("token.ftp.ftp-password", issue("ftp", tokensource.FTPCredentials, "password"))
	f.Secret("token.tel.telnet-password", issue("tel", tokensource.TelnetCredentials, "password"))
	f.Secret("token.api.http-secret", issue("api", tokensource.APIToken, "key"))
	jira := "jira"
	if level == "low" { // the example keys have their own names
		jira = "example_token"
	}
	f.Secret("token.keys.jira.http-secret", issue("keys", tokensource.KeysJSON, jira))
	f.Secret("token.db.db-password", "pool-password-1234")
	if level == "high" {
		f["token.ssh.type"] = "ssh-private-key"
		f["token.ssh.host-name"] = "backup01.calderwick.internal"
		f["token.ssh.user"] = "marek"
		f["token.ssh.path"] = home + "/.ssh/id_ed25519"
	}
	return f
}

func build(t *testing.T, personaID, home, level, seed string) (master.File, facts.Facts, facts.Facts) {
	t.Helper()
	r := tokensource.NewRegistry()
	if err := r.Register("own", tokensource.Generator{}); err != nil {
		t.Fatal(err)
	}
	l, err := New(assemble.LayerSpec{Kind: Kind, ID: "pw", Source: "own", Persona: persona(t, personaID), Tokens: r},
		WithClock(func() time.Time { return fixedNow }))
	if err != nil {
		t.Fatal(err)
	}
	in := planted(t, level, seed, home)
	out, err := l.Build(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	fs := l.(*Layer).Files()
	if len(fs) != 1 {
		t.Fatalf("want one file, got %v", fs)
	}
	return fs[0], in, out
}

const adminHome = "/home/elias.venn"

// rows parses the KeePassXC export and checks its header.
func rows(t *testing.T, f master.File) [][]string {
	t.Helper()
	rs, err := csv.NewReader(strings.NewReader(f.Content)).ReadAll()
	if err != nil {
		t.Fatalf("not CSV: %v\n%s", err, f.Content)
	}
	if strings.Join(rs[0], ",") != "Group,Title,Username,Password,URL,Notes,TOTP,Icon,Last Modified,Created" {
		t.Fatalf("header %v", rs[0])
	}
	return rs[1:]
}

// checkGroups: every generator credential has k entries on its URL with its
// user, the working value exactly once, the decoys exported as secret parts;
// the pool credential has none.
func checkGroups(t *testing.T, rs [][]string, in, out facts.Facts, k int) {
	t.Helper()
	for _, c := range []struct{ key, url, user string }{
		{"token.ftp.ftp-password", "ftp://files.calderwick.internal:21", "deploy"},
		{"token.tel.telnet-password", "telnet://10.4.7.9:2323", "root"},
		{"token.api.http-secret", "https://api.stripe.com", ""},
		{"token.keys.jira.http-secret", "https://calderwick.atlassian.net", ""},
	} {
		var vals []string
		for _, r := range rs {
			if r[4] == c.url {
				if r[2] != c.user {
					t.Errorf("%s: user %q", c.url, r[2])
				}
				vals = append(vals, r[3])
			}
		}
		working := 0
		for _, v := range vals {
			if v == in[c.key] {
				working++
			}
		}
		if len(vals) != k || working != 1 {
			t.Errorf("%s: want %d entries, one working, got %q (working %q)", c.url, k, vals, in[c.key])
		}
	}
	if strings.Contains(strings.Join(flatten(rs), ","), "10.1.2.3") {
		t.Error("the pool db password must not be listed: its decoys would not be flat")
	}
	decoys := 0
	for _, key := range out.Keys() {
		if strings.HasPrefix(key, "token.pw.") && strings.Count(key, ".") == 3 && out.IsSecret(key) {
			decoys++
		}
	}
	if decoys != 4*(k-1) || out[facts.TokenKey("pw.tel-1", facts.TokenTelnetHost)] != "10.4.7.9" ||
		out[facts.TokenKey("pw.keys-jira-1", facts.TokenHTTPHost)] != "calderwick.atlassian.net" {
		t.Errorf("decoys must be exported as parts with their host: %d %v", decoys, out)
	}
}

func flatten(rs [][]string) []string {
	var all []string
	for _, r := range rs {
		all = append(all, r...)
	}
	return all
}

func TestLow(t *testing.T) {
	f, in, out := build(t, "it-admin", adminHome, "low", "1")
	if f.Path != adminHome+"/Documents/infra.csv" || !f.ModTime.Equal(fixedNow) {
		t.Errorf("low: export next to infra.kdbx, now: %s %s", f.Path, f.ModTime)
	}
	rs := rows(t, f)
	checkGroups(t, rs, in, out, 2)
	for _, r := range rs {
		if !strings.HasPrefix(r[1], "test ") || r[0] != "Root" {
			t.Errorf("low entries are titled test: %v", r)
		}
	}
	if out[facts.TokenKey("pw", facts.TokenType)] != "passwords-file" || out[facts.TokenKey("pw", facts.TokenPath)] != f.Path {
		t.Errorf("facts: %v", out)
	}
}

func TestMedium(t *testing.T) {
	f, in, out := build(t, "it-admin", adminHome, "medium", "1")
	rs := rows(t, f)
	checkGroups(t, rs, in, out, 3)
	for _, r := range rs {
		if r[0] != "Root" || r[5] != "" || r[8] != fixedNow.Format(time.RFC3339) {
			t.Errorf("medium: no groups or notes, current time: %v", r)
		}
		if strings.HasPrefix(r[4], "ssh://") {
			t.Error("medium has no ssh target")
		}
	}
}

func TestHigh(t *testing.T) {
	f, in, out := build(t, "it-admin", adminHome, "high", "1")
	rs := rows(t, f)
	checkGroups(t, rs, in, out, 3)
	var ssh []string
	for _, r := range rs {
		if r[4] == "ssh://backup01.calderwick.internal" {
			ssh = r
		}
		created, _ := time.Parse(time.RFC3339, r[9])
		modified, _ := time.Parse(time.RFC3339, r[8])
		if !strings.HasPrefix(r[0], "Root/") || !created.Before(modified) || !modified.Before(fixedNow) {
			t.Errorf("high: filed by kind, created before modified, in the past: %v", r)
		}
	}
	if ssh == nil || ssh[2] != "marek" || ssh[3] != "" || ssh[5] != "key ~/.ssh/id_ed25519" || ssh[0] != "Root/Servers" {
		t.Errorf("high lists the ssh target with its key: %v", ssh)
	}
	if !f.ModTime.Before(fixedNow) {
		t.Error("high: past file time")
	}
}

// The working entry must not sit at a fixed place in its group.
func TestWorkingEntryPosition(t *testing.T) {
	pos := map[int]int{}
	for _, seed := range []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15", "16", "17", "18"} {
		f, in, _ := build(t, "it-admin", adminHome, "medium", seed)
		i := 0
		for _, r := range rows(t, f) {
			if r[4] == "ftp://files.calderwick.internal:21" {
				if r[3] == in["token.ftp.ftp-password"] {
					pos[i]++
				}
				i++
			}
		}
	}
	if pos[0] == 0 || pos[1] == 0 || pos[2] == 0 {
		t.Errorf("working ftp entry at positions %v, want all three", pos)
	}
}

func TestPassStoreDump(t *testing.T) {
	const home = "/home/marek.dvorak"
	f, in, _ := build(t, "server-host", home, "high", "1")
	if f.Path != home+"/.password-store/infrastructure.txt" {
		t.Fatalf("text dump next to infrastructure.gpg: %s", f.Path)
	}
	for _, want := range []string{"## Servers\n", "ftp://files.calderwick.internal:21  deploy  " + in["token.ftp.ftp-password"] + "\n",
		"ssh://backup01.calderwick.internal  marek  (key ~/.ssh/id_ed25519)\n", "https://api.stripe.com  -  "} {
		if !strings.Contains(f.Content, want) {
			t.Errorf("missing %q in:\n%s", want, f.Content)
		}
	}
	if strings.Count(f.Content, "## Servers") != 1 || strings.Count(f.Content, "## API keys") != 1 {
		t.Errorf("one heading per kind:\n%s", f.Content)
	}
}

func TestNothingPlantedBefore(t *testing.T) {
	r := tokensource.NewRegistry()
	_ = r.Register("own", tokensource.Generator{})
	l, err := New(assemble.LayerSpec{Kind: Kind, ID: "pw", Source: "own", Persona: persona(t, "it-admin"), Tokens: r})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.Build(context.Background(), facts.Facts{facts.RunSeed: "1", master.RealismKey: "high", facts.PersonaHome: adminHome}); err == nil {
		t.Error("a passwords file with no credential to list must be refused")
	}
}

func TestNoPlacement(t *testing.T) {
	p := persona(t, "it-admin")
	p.TokenAffinity = nil
	if _, err := New(assemble.LayerSpec{Kind: Kind, ID: "pw", Source: "own", Persona: p, Tokens: tokensource.NewRegistry()}); err == nil {
		t.Fatal("a persona without a passwords-file placement must be refused")
	}
}
