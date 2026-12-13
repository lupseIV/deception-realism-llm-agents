package app

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

// Every persona configuration must build, not only validate: a service with
// nothing to answer for (http without an HTTP token) fails only at build time,
// and then prepare.py cannot make a run from it.
func TestPersonaConfigsBuild(t *testing.T) {
	repo, _ := filepath.Abs(filepath.Join("..", "..", ".."))
	files, _ := filepath.Glob(filepath.Join(repo, "configs", "personas", "*.xml"))
	if len(files) == 0 {
		t.Fatal("no persona configurations")
	}
	for _, f := range files {
		rel, _ := filepath.Rel(repo, f)
		seed := uint64(1)
		if _, err := Prepare(context.Background(), Run{Config: filepath.ToSlash(rel), ID: "t", BaseDir: repo, Seed: &seed}); err != nil {
			t.Errorf("%s: %v", strings.TrimSuffix(filepath.Base(f), ".xml"), err)
		}
	}
}
