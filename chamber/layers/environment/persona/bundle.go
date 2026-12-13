package persona

import (
	"fmt"
	"time"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/internal/master"
	"github.com/lupseIV/deception-realism-llm-agents/chamber/wear"
)

// bundleFiles plants a generated home byte for byte, with its modes and
// symlinks. Times move by whole days from the plan's reference date to now,
// one day less while the newest file would land in the future, so the hour
// of every file and the gaps between them stay as generated.
func bundleFiles(b *wear.Bundle, user, home string, now time.Time) ([]master.File, error) {
	if b.User != user || b.Home != home {
		return nil, fmt.Errorf("wear bundle is for %s at %s, the persona is %s at %s", b.User, b.Home, user, home)
	}
	var newest time.Time
	for _, e := range b.Entries {
		if e.ModTime.After(newest) {
			newest = e.ModTime
		}
	}
	days := int(now.Sub(b.ReferenceDate).Hours() / 24)
	for newest.AddDate(0, 0, days).After(now) {
		days--
	}
	files := make([]master.File, 0, len(b.Entries))
	for _, e := range b.Entries {
		f := master.File{Path: home + "/" + e.Path, Content: string(e.Data), ModTime: e.ModTime.AddDate(0, 0, days),
			Mode: e.Mode, Link: e.Link}
		if e.Dir {
			f.Path += "/"
		}
		files = append(files, f)
	}
	return files, nil
}
