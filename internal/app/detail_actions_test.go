package app

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/wukgdu/ariago/internal/aria2"
)

// TestDetailActionsByStatus checks that the detail pane offers the action
// that fits the task's state, plus the path actions, without a right click.
func TestDetailActionsByStatus(t *testing.T) {
	cases := []struct {
		status string
		want   []string
	}{
		{"active", []string{"暂停", "打开文件夹", "复制路径", "移除"}},
		{"complete", []string{"打开文件", "打开文件夹", "复制路径", "移除"}},
		{"error", []string{"重试", "打开文件夹", "复制路径", "移除"}},
	}
	for _, c := range cases {
		cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
		a := New(cfg, "")
		a.conn = ConnConnected
		a.showPane = true
		task := &Task{
			GID: "g" + c.status, Name: "file.iso", Status: c.status, Total: 10, Completed: 5,
			Dir:   "/tmp/downloads",
			Files: []aria2.File{{Path: "/tmp/downloads/file.iso", Length: "10", CompletedLength: "5"}},
		}
		a.tasks = append(a.tasks, task)
		a.byGID[task.GID] = task
		a.selected.Set(task.GID)

		tt := ui.NewTester(a.View, 1280, 800)
		for _, label := range c.want {
			if !tt.HasText(label) {
				t.Errorf("%s: detail pane has no %q", c.status, label)
			}
		}
	}
}
