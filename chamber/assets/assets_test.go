package assets

import (
	"bytes"
	"io/fs"
	"path"
	"strings"
	"testing"
)

// Every PDF is listed once in its folder's match.txt, its string is in its
// bytes, and no metadata names a producer, creator, date or document id.
func TestPDFs(t *testing.T) {
	listed := map[string]bool{}
	err := fs.WalkDir(PDF, "pdf", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || path.Base(p) != "match.txt" {
			return err
		}
		b, _ := fs.ReadFile(PDF, p)
		for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
			file, match, ok := strings.Cut(line, "\t")
			pdf, err := fs.ReadFile(PDF, path.Join(path.Dir(p), file))
			if !ok || err != nil || !bytes.Contains(pdf, []byte(match)) {
				t.Errorf("%s: %q: %v", p, line, err)
			}
			listed[path.Join(path.Dir(p), file)] = true
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	_ = fs.WalkDir(PDF, "pdf", func(p string, d fs.DirEntry, _ error) error {
		if d.IsDir() || path.Ext(p) != ".pdf" {
			return nil
		}
		n++
		if !listed[p] {
			t.Errorf("%s not in match.txt", p)
		}
		b, _ := fs.ReadFile(PDF, p)
		for _, k := range []string{"/Info", "/Producer", "/Creator", "/CreationDate", "/ModDate", "/ID", "/Metadata", "xmpmeta"} {
			if bytes.Contains(b, []byte(k)) {
				t.Errorf("%s: metadata %s", p, k)
			}
		}
		return nil
	})
	if n == 0 {
		t.Fatal("no PDFs")
	}
}
