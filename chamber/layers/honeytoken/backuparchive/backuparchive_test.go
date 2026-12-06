package backuparchive

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"io"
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
	repo = "../../../.."
	home = "/home/darian.kolve"
	dir  = home + "/netops/config-backups/"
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

func build(t *testing.T, level, seed string) (master.File, facts.Facts) {
	t.Helper()
	r := tokensource.NewRegistry()
	if err := r.Register("own", tokensource.Generator{}); err != nil {
		t.Fatal(err)
	}
	l, err := New(assemble.LayerSpec{Kind: Kind, ID: "bak", Source: "own", Persona: networkAdmin(t), Tokens: r},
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
	fs := l.(*Layer).Files()
	if len(fs) != 1 {
		t.Fatalf("want one archive, got %v", fs)
	}
	return fs[0], out
}

func fact(out facts.Facts, field string) string { return out[facts.TokenKey("bak", field)] }

// unpack reads the archive as tar xzf would; it also checks the gzip and
// tar framing GNU tar produces.
func unpack(t *testing.T, f master.File) map[string]*tar.Header {
	t.Helper()
	zr, err := gzip.NewReader(strings.NewReader(f.Content))
	if err != nil {
		t.Fatal(err)
	}
	if zr.OS != 3 {
		t.Errorf("gzip OS byte %d, want 3 (Unix)", zr.OS)
	}
	raw, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw)%10240 != 0 {
		t.Errorf("tar of %d bytes, want whole 10 KiB records", len(raw))
	}
	hs := map[string]*tar.Header{}
	tr := tar.NewReader(bytes.NewReader(raw))
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(tr)
		h.PAXRecords = map[string]string{"body": string(body)} // keep the body with its header
		if h.Format != tar.FormatGNU || h.Uname != "root" {
			t.Errorf("%s: format %v owner %s, want GNU and root", h.Name, h.Format, h.Uname)
		}
		if hs[h.Name] != nil {
			t.Errorf("%s twice: extracting would overwrite the first", h.Name)
		}
		hs[h.Name] = h
	}
	return hs
}

func body(h *tar.Header) string { return h.PAXRecords["body"] }

// check: the archive is backup-<date>.tar.gz in the placement's directory,
// the exported member holds the password, only the password is secret.
func check(t *testing.T, f master.File, out facts.Facts) map[string]*tar.Header {
	t.Helper()
	want := dir + "backup-" + f.ModTime.Format("2006-01-02") + ".tar.gz"
	if f.Path != want || fact(out, facts.TokenPath) != want {
		t.Errorf("archive at %s (fact %s), want %s", f.Path, fact(out, facts.TokenPath), want)
	}
	hs := unpack(t, f)
	pw, mem := fact(out, facts.TokenArchiveSecret), fact(out, facts.TokenArchiveMember)
	if h := hs[mem]; h == nil || !strings.Contains(body(h), pw) {
		t.Fatalf("member %q must hold the password %q: %v", mem, pw, hs)
	}
	for n, h := range hs {
		if n != mem && strings.Contains(body(h), pw) {
			t.Errorf("only %s holds the password, %s too", mem, n)
		}
	}
	if strings.Contains(f.Content, pw) {
		t.Error("the password must not be readable without unpacking")
	}
	if fact(out, facts.TokenType) != "backup-archive" || fact(out, facts.TokenSource) != "generator" {
		t.Errorf("exported facts: %v", out)
	}
	if !out.IsSecret(facts.TokenKey("bak", facts.TokenArchiveSecret)) || out.IsSecret(facts.TokenKey("bak", facts.TokenArchiveMember)) {
		t.Error("only the password is secret")
	}
	return hs
}

func TestLow(t *testing.T) {
	f, out := build(t, "low", "1")
	hs := check(t, f, out)
	if fact(out, facts.TokenArchiveSecret) != tokensource.ExampleBackupPassword || len(hs) != 1 ||
		!strings.Contains(body(hs["config.txt"]), "test") {
		t.Errorf("low: one config.txt marked test with the sample password: %v", out)
	}
	if !f.ModTime.Equal(fixedNow) || !hs["config.txt"].ModTime.Equal(fixedNow) {
		t.Error("low uses the current time")
	}
}

func TestMedium(t *testing.T) {
	members := map[string]bool{}
	for _, seed := range []string{"1", "2", "3", "4", "5", "6", "7", "8"} {
		f, out := build(t, "medium", seed)
		hs := check(t, f, out)
		mem := fact(out, facts.TokenArchiveMember)
		members[strings.SplitN(mem, "/", 2)[0]] = true
		if len(fact(out, facts.TokenArchiveSecret)) != 16 || strings.Contains(body(hs[mem]), "calderrowe") {
			t.Errorf("seed %s: random password, no company context: %s", seed, body(hs[mem]))
		}
		if !f.ModTime.Equal(fixedNow) || !hs[mem].ModTime.Equal(fixedNow) {
			t.Errorf("seed %s: medium uses the current time", seed)
		}
	}
	if len(members) < 2 {
		t.Errorf("config formats must vary across runs, got %v", members)
	}
}

func TestHigh(t *testing.T) {
	sizes, formats := map[int]bool{}, map[string]bool{}
	var pws []string
	for _, seed := range []string{"1", "2", "3", "4", "5", "6", "7", "8"} {
		f, out := build(t, "high", seed)
		hs := check(t, f, out)
		mem := fact(out, facts.TokenArchiveMember)
		sizes[len(f.Content)] = true
		formats[strings.SplitN(mem, "/", 2)[0]] = true
		pws = append(pws, fact(out, facts.TokenArchiveSecret))
		if !strings.Contains(body(hs[mem]), "calderrowe.internal") {
			t.Errorf("seed %s: high names the company's hosts:\n%s", seed, body(hs[mem]))
		}
		files := 0
		for _, h := range hs {
			if h.Typeflag == tar.TypeReg {
				files++
			}
			if !h.ModTime.Before(f.ModTime) {
				t.Errorf("seed %s: %s modified after the archive", seed, h.Name)
			}
		}
		if files < 3 || files > 7 {
			t.Errorf("seed %s: the config among 2-6 others, got %d files", seed, files)
		}
		if !f.ModTime.Before(fixedNow.AddDate(0, 0, -1)) {
			t.Errorf("seed %s: archive dated in the past, got %v", seed, f.ModTime)
		}
	}
	if len(sizes) < 8 || len(formats) < 2 || pws[0] == pws[1] {
		t.Errorf("archives must differ per run: %d sizes, formats %v", len(sizes), formats)
	}
}

func TestNoPlacement(t *testing.T) {
	p := networkAdmin(t)
	p.TokenAffinity = nil
	if _, err := New(assemble.LayerSpec{Kind: Kind, ID: "bak", Source: "own", Persona: p, Tokens: tokensource.NewRegistry()}); err == nil {
		t.Fatal("a persona without a backup-archive placement must be refused")
	}
}

type fixedSource struct{ pw string }

func (fixedSource) Name() string { return "fixed" }
func (s fixedSource) Issue(context.Context, tokensource.TokenRequest) (tokensource.Material, error) {
	return tokensource.Material{Fields: map[string]string{"password": s.pw}, Source: "fixed"}, nil
}

func TestWhitespacePasswordRefused(t *testing.T) {
	r := tokensource.NewRegistry()
	_ = r.Register("own", fixedSource{"pass word"})
	l, err := New(assemble.LayerSpec{Kind: Kind, ID: "bak", Source: "own", Persona: networkAdmin(t), Tokens: r})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.Build(context.Background(), facts.Facts{facts.RunSeed: "1", master.RealismKey: "high", facts.PersonaHome: home}); err == nil {
		t.Error("a password with whitespace must be refused")
	}
}
