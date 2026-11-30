package main

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/wukgdu/ariago/internal/app"
)

func TestView(t *testing.T) {
	cfg := app.DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	cfg.Theme = app.ThemeLight
	a := app.New(cfg, "")
	tt := ui.NewTester(a.View, 1280, 800)
	if !tt.HasText("AriaGo") {
		t.Fatalf("title missing: %q", tt.Texts())
	}
	if !tt.HasText("还没有下载任务") {
		t.Fatalf("empty state missing: %q", tt.Texts())
	}
	if err := tt.Click("＋  新建任务"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("新建下载") {
		t.Fatalf("add dialog did not open: %q", tt.Texts())
	}
}
