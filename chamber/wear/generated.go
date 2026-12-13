package wear

import (
	"archive/tar"
	"compress/gzip"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"strings"
	"time"
)

// Generated bundles, written by wear-gen/collect.py:
//
//	generated/<persona>/<level>.tar.gz   the home below /home/<user>
//	generated/<persona>/manifest.json    per level: reference_date, user, home, files
//
// A persona with a bundle is planted from it alone, at every level; the
// templates above are for personas without one.
//
//go:embed all:generated
var generated embed.FS

// Bundle is one persona's generated home at one level.
type Bundle struct {
	User, Home    string
	ReferenceDate time.Time // the "today" of the plan; mtimes are shifted from it to the run date
	Entries       []Entry   // in archive order: every directory before what is in it
}

// Entry is one path below the home.
type Entry struct {
	Path    string // relative to the home
	Dir     bool
	Link    string // symlink target
	Mode    fs.FileMode
	ModTime time.Time
	Data    []byte
}

type manifest struct {
	Persona string `json:"persona"`
	Levels  map[string]struct {
		ReferenceDate string `json:"reference_date"`
		User          string `json:"user"`
		Home          string `json:"home"`
	} `json:"levels"`
}

// Generated returns the bundle of persona id and user for a level, or nil
// when there is none: no bundle for the id, or one made for another user
// with the same id (the frozen test persona). A bundle for this user
// without the level is an error.
func Generated(persona, user, level string) (*Bundle, error) {
	return generatedFS(generated, persona, user, level)
}

func generatedFS(fsys fs.FS, persona, user, level string) (*Bundle, error) {
	dir := path.Join("generated", persona)
	raw, err := fs.ReadFile(fsys, path.Join(dir, "manifest.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var m manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("wear: %s manifest: %w", persona, err)
	}
	ours := false
	for _, l := range m.Levels {
		ours = ours || l.User == user
	}
	if !ours {
		return nil, nil
	}
	lv, ok := m.Levels[level]
	if !ok || m.Persona != persona || lv.User != user {
		return nil, fmt.Errorf("wear: persona %q (user %s) has a generated bundle without level %s", persona, user, level)
	}
	ref, err := time.Parse(time.DateOnly, lv.ReferenceDate)
	if err != nil {
		return nil, fmt.Errorf("wear: %s %s reference_date: %w", persona, level, err)
	}
	f, err := fsys.Open(path.Join(dir, level+".tar.gz"))
	if err != nil {
		return nil, fmt.Errorf("wear: %s %s: %w", persona, level, err)
	}
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		return nil, fmt.Errorf("wear: %s %s: %w", persona, level, err)
	}
	b := &Bundle{User: lv.User, Home: lv.Home, ReferenceDate: ref}
	tr := tar.NewReader(zr)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("wear: %s %s: %w", persona, level, err)
		}
		name := path.Clean(h.Name)
		if !fs.ValidPath(name) || name == "." || strings.HasPrefix(name, "..") {
			return nil, fmt.Errorf("wear: %s %s: bad path %q", persona, level, h.Name)
		}
		e := Entry{Path: name, Mode: fs.FileMode(h.Mode).Perm(), ModTime: h.ModTime}
		switch h.Typeflag {
		case tar.TypeDir:
			e.Dir = true
		case tar.TypeSymlink:
			e.Link = h.Linkname
		case tar.TypeReg:
			if e.Data, err = io.ReadAll(tr); err != nil {
				return nil, fmt.Errorf("wear: %s %s %s: %w", persona, level, name, err)
			}
		default:
			return nil, fmt.Errorf("wear: %s %s: %s has unsupported type %q", persona, level, name, h.Typeflag)
		}
		b.Entries = append(b.Entries, e)
	}
	return b, nil
}
