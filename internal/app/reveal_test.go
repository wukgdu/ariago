package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestRevealScrollsAddedTask checks that a task added while the list is
// scrolled elsewhere comes into view at the top.
func TestRevealScrollsAddedTask(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	cfg.Theme = ThemeLight
	a := New(cfg, "")
	a.conn = ConnConnected
	now := time.Now()
	for i := 0; i < 12; i++ {
		task := &Task{
			GID: fmt.Sprintf("g%02d", i), Name: fmt.Sprintf("file-%02d.iso", i),
			Status: "waiting", Total: 1 << 30, Dir: "/tmp", AddedAt: now,
		}
		a.tasks = append(a.tasks, task)
		a.byGID[task.GID] = task
	}
	a.selected.Set(a.tasks[0].GID)
	a.sel.Add(a.selected.Peek())
	a.reveal.Set(a.tasks[8].GID)

	ui.Render(a.View, 1280, 480, 1)

	first, last := a.listEl.Visible()
	if first != 8 || last < 8 {
		t.Fatalf("list shows rows %d..%d after adding row 8, want it at the top", first, last)
	}
	if a.reveal.Peek() != "" {
		t.Fatalf("reveal = %q after the list showed the task, want it cleared", a.reveal.Peek())
	}
	if a.selected.Peek() != a.tasks[8].GID {
		t.Fatalf("selected = %q after adding row 8, want it selected", a.selected.Peek())
	}
	if !a.sel.Has(a.tasks[8].GID) || a.sel.Has(a.tasks[0].GID) {
		t.Fatalf("selection = %v, want only the added task", a.sel)
	}
}
