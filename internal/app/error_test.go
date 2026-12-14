package app

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestErrorDetail(t *testing.T) {
	task := &Task{ErrorCode: 9, ErrorText: "No space left on device"}
	got := task.ErrorDetail()
	for _, want := range []string{"错误码 9", "磁盘空间不足", "No space left on device"} {
		if !strings.Contains(got, want) {
			t.Errorf("ErrorDetail() = %q, want it to contain %q", got, want)
		}
	}

	unknown := (&Task{ErrorCode: 999, ErrorText: "weird"}).ErrorDetail()
	if !strings.Contains(unknown, "错误码 999") || !strings.Contains(unknown, "weird") {
		t.Errorf("unknown code detail = %q", unknown)
	}
	if got := (&Task{}).ErrorDetail(); got != "下载失败" {
		t.Errorf("empty detail = %q", got)
	}
}

func TestDetailShowsErrorCode(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	a.conn = ConnConnected
	a.showPane = true
	task := &Task{
		GID: "e", Name: "file.iso", Status: "error", Total: 10,
		ErrorCode: 9, ErrorText: "No space left on device",
	}
	a.tasks = append(a.tasks, task)
	a.byGID[task.GID] = task
	a.selected.Set(task.GID)

	tt := ui.NewTester(a.View, 1280, 800)
	for _, want := range []string{"错误码 9", "磁盘空间不足", "No space left on device"} {
		if !tt.HasText(want) {
			t.Errorf("detail pane has no %q", want)
		}
	}
}
