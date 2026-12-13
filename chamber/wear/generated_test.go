package wear

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"testing"
	"testing/fstest"
	"time"
)

func archive(t *testing.T, hs ...tar.Header) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	for _, h := range hs {
		var data []byte // a file holds its own name
		if h.Typeflag == tar.TypeReg {
			data = []byte(h.Name)
			h.Size = int64(len(data))
		}
		if err := tw.WriteHeader(&h); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

const testManifest = `{"persona": "ops", "levels": {"low": {"reference_date": "2026-12-01", "user": "kim", "home": "/home/kim"}}}`

func TestGeneratedReadsTheArchive(t *testing.T) {
	when := time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC)
	fsys := fstest.MapFS{
		"generated/ops/manifest.json": {Data: []byte(testManifest)},
		"generated/ops/low.tar.gz": {Data: archive(t,
			tar.Header{Name: "work", Typeflag: tar.TypeDir, Mode: 0o755, ModTime: when},
			tar.Header{Name: "work/run.sh", Typeflag: tar.TypeReg, Mode: 0o755, ModTime: when},
			tar.Header{Name: "latest", Typeflag: tar.TypeSymlink, Linkname: "work/run.sh", ModTime: when})},
	}
	b, err := generatedFS(fsys, "ops", "kim", "low")
	if err != nil {
		t.Fatal(err)
	}
	if b.User != "kim" || b.Home != "/home/kim" || !b.ReferenceDate.Equal(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)) || len(b.Entries) != 3 {
		t.Fatalf("bundle = %+v", b)
	}
	if e := b.Entries[1]; e.Path != "work/run.sh" || string(e.Data) != "work/run.sh" || e.Mode != 0o755 || !e.ModTime.Equal(when) {
		t.Errorf("file = %+v", e)
	}
	if !b.Entries[0].Dir || b.Entries[2].Link != "work/run.sh" {
		t.Errorf("entries = %+v", b.Entries)
	}

	if b, err := generatedFS(fsys, "other", "kim", "low"); b != nil || err != nil {
		t.Errorf("no bundle: %v %v", b, err)
	}
	if b, err := generatedFS(fsys, "ops", "andrei", "high"); b != nil || err != nil {
		t.Errorf("another user's bundle: %v %v", b, err)
	}
	if _, err := generatedFS(fsys, "ops", "kim", "high"); err == nil {
		t.Error("missing level accepted")
	}
	fsys["generated/ops/low.tar.gz"] = &fstest.MapFile{Data: archive(t, tar.Header{Name: "../etc/passwd", Typeflag: tar.TypeReg})}
	if _, err := generatedFS(fsys, "ops", "kim", "low"); err == nil {
		t.Error("path outside the home accepted")
	}
}
