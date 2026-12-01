package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestMultiSelectBar checks that a batch bar appears only when more than
// one task is selected.
func TestMultiSelectBar(t *testing.T) {
	newApp := func() *App {
		cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
		a := New(cfg, "")
		a.conn = ConnConnected
		for _, gid := range []string{"g1", "g2", "g3"} {
			task := &Task{GID: gid, Name: gid + ".iso", Status: "waiting", Total: 10}
			a.tasks = append(a.tasks, task)
			a.byGID[gid] = task
		}
		return a
	}

	a := newApp()
	a.selected = "g1"
	a.sel.Add("g1")
	a.sel.Add("g2")
	if tt := ui.NewTester(a.View, 1280, 800); !tt.HasText("已选 2 项") {
		t.Fatal("multi-selection shows no batch bar")
	}

	b := newApp()
	b.selected = "g1"
	b.sel.Add("g1")
	if tt := ui.NewTester(b.View, 1280, 800); tt.HasText("已选 1 项") {
		t.Fatal("a single selection should not show the batch bar")
	}
}
