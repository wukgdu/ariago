package app

import (
	"testing"

	"github.com/wukgdu/ariago/internal/aria2"
)

func TestNonActiveTaskHasNoLiveSpeed(t *testing.T) {
	s := aria2.Status{
		GID: "g", Status: "active",
		DownloadSpeed: "1000", UploadSpeed: "100", Connections: "4",
	}
	if task := taskFromStatus(s); task.DownSpeed != 1000 || task.Connections != 4 {
		t.Fatalf("active task = %+v, want its live rate", task)
	}
	for _, status := range []string{"waiting", "paused", "complete", "error"} {
		s.Status = status
		task := taskFromStatus(s)
		if task.DownSpeed != 0 || task.UpSpeed != 0 || task.Connections != 0 {
			t.Errorf("%s task = %+v, want no live rate", status, task)
		}
	}
}

func TestSpeedHistoryEndsAtZero(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	cfg.NotifyComplete = false
	cfg.NotifyError = false
	a := New(cfg, "")
	mk := func(status string, speed int64) *Task {
		return &Task{GID: "g", Name: "file.iso", Status: status, Total: 100, Completed: 50, DownSpeed: speed}
	}

	a.apply(Snapshot{Tasks: []*Task{mk("active", 500)}})
	if pts := a.speedHist["g"]; len(pts) == 0 || pts[len(pts)-1] != 500 {
		t.Fatalf("history = %v, want the active rate", pts)
	}

	a.apply(Snapshot{Tasks: []*Task{mk("error", 800)}})
	pts := a.speedHist["g"]
	if len(pts) == 0 || pts[len(pts)-1] != 0 {
		t.Fatalf("history = %v, want a zero after the failure", pts)
	}
}
