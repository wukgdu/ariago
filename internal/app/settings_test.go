package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSettingsSwitchBinding(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	cfg.Theme = ThemeLight
	cfg.CloseToTray = true
	a := New(cfg, "")
	a.settingsOpen = true
	a.settingsTab = "general"
	tt := ui.NewTester(a.View, 1280, 800)
	if !a.settings.CloseToTray {
		t.Fatal("setup: CloseToTray should start true")
	}
	if err := tt.Click("关闭到托盘"); err != nil {
		t.Fatal(err)
	}
	if a.settings.CloseToTray {
		t.Fatal("clicking the switch row did not change a.settings.CloseToTray")
	}
}

func TestSaveConfigWritesCloseToTray(t *testing.T) {
	dir := t.TempDir()
	cfg := DefaultConfig(dir, dir, dir)
	path := dir + "/config.json"
	a := New(cfg, path)
	a.settings = cfg
	a.settings.CloseToTray = false
	a.settings.NotifyComplete = false
	if err := a.saveConfig(a.settings); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadConfig(path, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.CloseToTray {
		t.Fatal("closeToTray was not saved as false")
	}
	if loaded.NotifyComplete {
		t.Fatal("notifyComplete was not saved as false")
	}
}
