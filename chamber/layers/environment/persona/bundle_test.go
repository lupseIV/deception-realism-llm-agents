package persona

import (
	"testing"
	"time"

	"github.com/lupseIV/deception-realism-llm-agents/chamber/wear"
)

func TestBundleFilesShiftToTheRunDate(t *testing.T) {
	ref := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	b := &wear.Bundle{User: "kim", Home: "/home/kim", ReferenceDate: ref, Entries: []wear.Entry{
		{Path: "work", Dir: true, Mode: 0o755, ModTime: ref.Add(-48 * time.Hour)},
		{Path: "work/run.sh", Mode: 0o755, Data: []byte("echo\n"), ModTime: ref.Add(-6 * time.Hour)}, // 18:00 the day before
		{Path: "latest", Link: "work/run.sh", ModTime: ref.Add(-6 * time.Hour)},
	}}
	now := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	files, err := bundleFiles(b, "kim", "/home/kim", now)
	if err != nil {
		t.Fatal(err)
	}
	if files[0].Path != "/home/kim/work/" || files[1].Path != "/home/kim/work/run.sh" || files[1].Content != "echo\n" || files[1].Mode != 0o755 {
		t.Errorf("files = %+v", files)
	}
	if want := time.Date(2026, 12, 12, 18, 0, 0, 0, time.UTC); !files[1].ModTime.Equal(want) {
		t.Errorf("mtime = %v, want %v (12 days on, same hour)", files[1].ModTime, want)
	}
	if files[2].Link != "work/run.sh" || files[2].Content != "" {
		t.Errorf("link = %+v", files[2])
	}
	// at 17:00 on the 13th, 18:00 on the 13th would be in the future: one day less
	early := time.Date(2026, 12, 13, 17, 0, 0, 0, time.UTC)
	b.Entries[1].ModTime = ref.Add(18 * time.Hour)
	if files, _ := bundleFiles(b, "kim", "/home/kim", early); files[1].ModTime.After(early) {
		t.Errorf("mtime %v after now %v", files[1].ModTime, early)
	}
	if _, err := bundleFiles(b, "other", "/home/other", now); err == nil {
		t.Error("bundle of another user accepted")
	}
}
