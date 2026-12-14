package app

import "testing"

func namesOf(tasks []*Task) []string {
	out := make([]string, len(tasks))
	for i, t := range tasks {
		out[i] = t.Name
	}
	return out
}

func newSortApp(t *testing.T) *App {
	t.Helper()
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	a.conn = ConnConnected
	for _, name := range []string{"b.iso", "a.iso", "c.iso"} {
		task := &Task{GID: name, Name: name, Status: "waiting", Total: 1}
		a.tasks = append(a.tasks, task)
		a.byGID[name] = task
	}
	return a
}

func TestVisibleTasksSortDirection(t *testing.T) {
	a := newSortApp(t)

	a.setSort("按名称", false)
	if got, want := namesOf(a.visibleTasks()), []string{"a.iso", "b.iso", "c.iso"}; !equalStrings(got, want) {
		t.Fatalf("ascending = %v, want %v", got, want)
	}

	a.setSort("按名称", true)
	if got, want := namesOf(a.visibleTasks()), []string{"c.iso", "b.iso", "a.iso"}; !equalStrings(got, want) {
		t.Fatalf("descending = %v, want %v", got, want)
	}
}

func TestSetSortKeepsChoice(t *testing.T) {
	a := newSortApp(t)
	a.setSort("按大小", true)
	cfg := a.configCopy()
	if cfg.Sort != "按大小" || !cfg.SortDesc {
		t.Fatalf("config sort = %q/%v, want 按大小/true", cfg.Sort, cfg.SortDesc)
	}
}

func TestNewUsesSavedSort(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	cfg.Sort = "按进度"
	cfg.SortDesc = true
	a := New(cfg, "")
	if sortModeOf(a.sortLabel.Peek()) != SortProgress || !a.sortDesc.Peek() || a.sortLabel.Peek() != "按进度" {
		t.Fatalf("sort = %v/%v/%q, want progress/desc", sortModeOf(a.sortLabel.Peek()), a.sortDesc.Peek(), a.sortLabel.Peek())
	}
}

func TestConfigNormalizeSort(t *testing.T) {
	def := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	cfg := def
	cfg.Sort = "nonsense"
	cfg.Normalize(def)
	if cfg.Sort != def.Sort {
		t.Fatalf("Sort = %q, want %q", cfg.Sort, def.Sort)
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
