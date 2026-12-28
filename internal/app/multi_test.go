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
	a.selected.Set("g1")
	a.sel.Add("g1")
	a.sel.Add("g2")
	if tt := ui.NewTester(a.View, 1280, 800); !tt.HasText("已选 2 项") {
		t.Fatal("multi-selection shows no batch bar")
	}

	b := newApp()
	b.selected.Set("g1")
	b.sel.Add("g1")
	if tt := ui.NewTester(b.View, 1280, 800); tt.HasText("已选 1 项") {
		t.Fatal("a single selection should not show the batch bar")
	}
}

// TestApplyDropsStaleSelection checks that a task that disappeared from a
// poll does not stay in the selection, which would count as one too many.
func TestApplyDropsStaleSelection(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	mk := func(gid, name string) *Task {
		return &Task{GID: gid, Name: name, Status: "waiting", Total: 10}
	}
	a.apply(Snapshot{Tasks: []*Task{mk("1", "a.iso"), mk("2", "b.iso")}})

	a.selected.Set("2")
	a.sel.Clear()
	a.sel.Add("2")

	a.apply(Snapshot{Tasks: []*Task{mk("1", "a.iso")}})

	if a.sel.Has("2") {
		t.Fatal("the removed task is still selected")
	}
	if a.sel.Len() != 1 || !a.sel.Has("1") {
		t.Fatalf("selection = %v, want just the first task", a.sel.Keys())
	}
	if a.selected.Peek() != "1" {
		t.Fatalf("selected = %q, want the first task", a.selected.Peek())
	}
}

func TestSelectedTasksFollowListOrder(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	for _, gid := range []string{"g3", "g1", "g2"} {
		task := &Task{GID: gid, Name: gid + ".iso", Status: "waiting"}
		a.tasks = append(a.tasks, task)
		a.byGID[gid] = task
	}
	a.sel.Add("g1")
	a.sel.Add("g2")
	a.sel.Add("g3")
	got := namesOf(a.selectedTasks())
	want := []string{"g3.iso", "g1.iso", "g2.iso"}
	if !equalStrings(got, want) {
		t.Fatalf("selected tasks = %v, want list order %v", got, want)
	}
}

func TestSelectedTasksUseVisibleSortOrder(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	for _, name := range []string{"b.iso", "a.iso"} {
		task := &Task{GID: name, Name: name, Status: "waiting"}
		a.tasks = append(a.tasks, task)
		a.byGID[name] = task
		a.sel.Add(name)
	}
	a.sortLabel.Set("按名称")
	got := namesOf(a.selectedTasks())
	want := []string{"a.iso", "b.iso"}
	if !equalStrings(got, want) {
		t.Fatalf("selected tasks = %v, want sorted visible order %v", got, want)
	}
}
