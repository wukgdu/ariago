package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestClearFinishedShortcut checks that the completed filter offers a way
// to clear the records it shows.
func TestClearFinishedShortcut(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	a.conn = ConnConnected
	task := &Task{GID: "g1", Name: "done.iso", Status: "complete", Total: 10, Completed: 10}
	a.tasks = append(a.tasks, task)
	a.byGID[task.GID] = task

	a.filter.Set(int(FilterComplete))
	if tt := ui.NewTester(a.View, 1280, 800); !tt.HasText("清空已完成") {
		t.Fatal("completed filter shows no clear button")
	}

	b := New(cfg, "")
	b.conn = ConnConnected
	b.tasks = append(b.tasks, task)
	b.byGID[task.GID] = task
	if tt := ui.NewTester(b.View, 1280, 800); tt.HasText("清空已完成") {
		t.Fatal("clear button should only show under the completed filter")
	}
}
