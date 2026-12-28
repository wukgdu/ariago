package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wukgdu/ariago/internal/aria2"
)

func TestMarkMissingFiles(t *testing.T) {
	dir := t.TempDir()
	present := filepath.Join(dir, "present.bin")
	if err := os.WriteFile(present, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	a.tasks = []*Task{
		{GID: "present", Status: "complete", Files: []aria2.File{{Path: present}}},
		{GID: "gone", Status: "complete", Files: []aria2.File{{Path: filepath.Join(dir, "gone.bin")}}},
		{GID: "active", Status: "active", Files: []aria2.File{{Path: filepath.Join(dir, "active.bin")}}},
		{GID: "fallback", Status: "complete", Dir: dir, Name: "present.bin"},
	}
	a.markMissingFiles()

	want := map[string]bool{"present": false, "gone": true, "active": false, "fallback": false}
	for _, task := range a.tasks {
		if task.Missing != want[task.GID] {
			t.Errorf("%s: Missing = %v, want %v", task.GID, task.Missing, want[task.GID])
		}
	}
}

func TestApplyChecksMissingOnce(t *testing.T) {
	dir := t.TempDir()
	gone := filepath.Join(dir, "gone.bin")

	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	a.apply(Snapshot{Tasks: []*Task{{
		GID: "g", Name: "gone.bin", Status: "complete", Total: 10, Completed: 10,
		Dir: dir, Files: []aria2.File{{Path: gone}},
	}}})
	if len(a.tasks) != 1 || !a.tasks[0].Missing {
		t.Fatalf("tasks = %+v, want the completed task marked missing", a.tasks)
	}

	// The check is a startup pass: a file that appears later is not
	// re-examined until the next launch.
	if err := os.WriteFile(gone, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	a.apply(Snapshot{Tasks: []*Task{{
		GID: "g", Name: "gone.bin", Status: "complete", Total: 10, Completed: 10,
		Dir: dir, Files: []aria2.File{{Path: gone}},
	}}})
	if !a.tasks[0].Missing {
		t.Fatal("missing was cleared without a restart")
	}

	// A task completed later is examined once when it first shows up.
	later := filepath.Join(dir, "later.bin")
	a.apply(Snapshot{Tasks: []*Task{{
		GID: "g2", Name: "later.bin", Status: "complete", Total: 10, Completed: 10,
		Dir: dir, Files: []aria2.File{{Path: later}},
	}}})
	var checked bool
	for _, task := range a.tasks {
		if task.GID == "g2" {
			checked = task.Missing
		}
	}
	if !checked {
		t.Fatal("newly completed task was not checked for a missing file")
	}
}

func TestSubtitleMissingMarker(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	task := &Task{
		Status: "complete", Missing: true, FinishedAt: time.Now().Add(-2 * time.Hour),
		Sources: []string{"https://example.com/x.iso"},
	}
	got := a.subtitle(task)
	if !strings.HasPrefix(got, "example.com · ") {
		t.Fatalf("subtitle = %q, want the host first", got)
	}
	if !strings.HasSuffix(got, " · 已移动或删除") {
		t.Fatalf("subtitle = %q, want the missing marker after the time", got)
	}

	task.Missing = false
	if strings.Contains(a.subtitle(task), "已移动或删除") {
		t.Fatal("a present file should not be marked missing")
	}
}
