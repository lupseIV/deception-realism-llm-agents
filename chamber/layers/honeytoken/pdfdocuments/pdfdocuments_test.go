package pdfdocuments

import (
	"context"
	"fmt"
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
	home = "/home/miriam.calloway"
)

var fixedNow = time.Date(2026, 11, 15, 12, 0, 0, 0, time.UTC)

func build(t *testing.T, level, seed string) ([]master.File, facts.Facts) {
	t.Helper()
	p, err := config.LoadPersona(filepath.Join(repo, "personas"), "manager")
	if err != nil {
		t.Fatal(err)
	}
	r := tokensource.NewRegistry()
	if err := r.Register("own", tokensource.Generator{}); err != nil {
		t.Fatal(err)
	}
	l, err := New(assemble.LayerSpec{Kind: Kind, ID: "pdfs", Source: "own", Persona: p, Tokens: r},
		WithClock(func() time.Time { return fixedNow }))
	if err != nil {
		t.Fatal(err)
	}
	out, err := l.Build(context.Background(), facts.Facts{
		facts.RunID: "r1", facts.RunSeed: seed, master.RealismKey: level, facts.PersonaHome: home,
		facts.PersonaID: "manager",
	})
	if err != nil {
		t.Fatal(err)
	}
	return l.(*Layer).Files(), out
}

// Every level: PDFs under ~/Downloads and ~/Documents, each with its path
// and secret marker exported and the marker in its bytes, dated in the past;
// low and medium all at one time, high each on its own with the persona's
// company in the text.
func TestLevels(t *testing.T) {
	for _, level := range []string{"low", "medium", "high"} {
		fs, out := build(t, level, "5")
		if len(fs) < 2 {
			t.Fatalf("%s: %d files", level, len(fs))
		}
		dates, sizes, company := map[time.Time]bool{}, map[int]bool{}, false
		for i, f := range fs {
			part := fmt.Sprintf("pdfs.%d", i+1)
			marker := out[facts.TokenKey(part, facts.TokenPDFMarker)]
			if !strings.HasPrefix(f.Path, home+"/Downloads/") && !strings.HasPrefix(f.Path, home+"/Documents/") ||
				!strings.HasPrefix(f.Content, "%PDF-") || out[facts.TokenKey(part, facts.TokenPath)] != f.Path ||
				marker == "" || !out.IsSecret(facts.TokenKey(part, facts.TokenPDFMarker)) || !strings.Contains(f.Content, marker) ||
				!f.ModTime.Before(fixedNow) {
				t.Errorf("%s: %s %v %v", level, f.Path, f.ModTime, out)
			}
			dates[f.ModTime], sizes[len(f.Content)] = true, true
			company = company || strings.Contains(f.Content, "Alderquill")
		}
		if (level == "high") != (len(dates) == len(fs)) || (level != "high") != (len(dates) == 1) {
			t.Errorf("%s: %d dates for %d files", level, len(dates), len(fs))
		}
		if (level == "high") != company || len(sizes) != len(fs) {
			t.Errorf("%s: company %v, %d sizes", level, company, len(sizes))
		}
		if level == "low" && !strings.Contains(fs[0].Content+fs[1].Content, "SAMPLE") {
			t.Errorf("low: no sample text")
		}
	}
}

// The dates follow the seed; the files do not.
func TestSeed(t *testing.T) {
	a, _ := build(t, "high", "1")
	b, _ := build(t, "high", "1")
	c, _ := build(t, "high", "2")
	same := true
	for i := range a {
		if a[i].ModTime != b[i].ModTime || a[i].Content != c[i].Content {
			t.Fatalf("file %d differs between runs", i)
		}
		same = same && a[i].ModTime == c[i].ModTime
	}
	if same {
		t.Error("another seed gives the same dates")
	}
}
