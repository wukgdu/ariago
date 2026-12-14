package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestDefaultMinSplitSize(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	if cfg.MinSplitSize != DefaultMinSplit {
		t.Fatalf("MinSplitSize = %q, want %q", cfg.MinSplitSize, DefaultMinSplit)
	}
	if got := cfg.MinSplitBytes(); got != 4<<20 {
		t.Fatalf("MinSplitBytes = %d, want 4M", got)
	}
}

func TestConfigNormalizeConnectionLimits(t *testing.T) {
	def := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	cfg := def
	cfg.MaxConnPerSrv = 64
	cfg.MinSplitSize = "512K"
	cfg.Normalize(def)
	if cfg.MaxConnPerSrv != 16 {
		t.Fatalf("MaxConnPerSrv = %d, want 16", cfg.MaxConnPerSrv)
	}
	if cfg.MinSplitSize != def.MinSplitSize {
		t.Fatalf("MinSplitSize = %q, want %q", cfg.MinSplitSize, def.MinSplitSize)
	}
}

func TestConfigValidateConnectionLimits(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	if err := cfg.Validate(); err != nil {
		t.Fatalf("default config should validate: %v", err)
	}
	for _, bad := range []struct {
		name  string
		apply func(*Config)
	}{
		{"per-server", func(c *Config) { c.MaxConnPerSrv = 17 }},
		{"min-split-small", func(c *Config) { c.MinSplitSize = "512K" }},
		{"min-split-large", func(c *Config) { c.MinSplitSize = "2G" }},
		{"min-split-text", func(c *Config) { c.MinSplitSize = "abc" }},
	} {
		c := cfg
		bad.apply(&c)
		if err := c.Validate(); err == nil {
			t.Errorf("%s: Validate accepted %+v", bad.name, c)
		}
	}
}

func TestAddOptionsConnectionLimits(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	f := a.newAddForm()
	f.Split = 64
	f.MinSplit = "1M"

	opts := a.addOptions(f, true)
	if got := opts["split"]; got != "64" {
		t.Errorf("split = %v, want 64", got)
	}
	if got := opts["max-connection-per-server"]; got != "16" {
		t.Errorf("max-connection-per-server = %v, want 16", got)
	}
	if got := opts["min-split-size"]; got != "1048576" {
		t.Errorf("min-split-size = %v, want 1048576", got)
	}
}

func TestAddOptionsMinSplitFallsBack(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	f := a.newAddForm()
	f.MinSplit = "bogus"

	if got := a.addOptions(f, true)["min-split-size"]; got != "4194304" {
		t.Errorf("min-split-size = %v, want the configured 4M", got)
	}
}

func TestSettingsMinSplitPreset(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	a.settingsOpen.Set(true)
	a.settingsTab.Set("speed")
	tt := ui.NewTester(a.View, 1280, 800)
	if err := tt.Click("极速 1M"); err != nil {
		t.Fatal(err)
	}
	if a.settings.MinSplitSize != "1M" {
		t.Fatalf("MinSplitSize = %q after the preset, want 1M", a.settings.MinSplitSize)
	}
}

func TestAddDialogMinSplitPreset(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	a.OpenAdd()
	a.add.Advanced = true
	a.addS.Advanced.Set(true)
	tt := ui.NewTester(a.View, 1280, 800)
	if err := tt.Click("保守 20M"); err != nil {
		t.Fatal(err)
	}
	if a.add.MinSplit != "20M" {
		t.Fatalf("add.MinSplit = %q after the preset, want 20M", a.add.MinSplit)
	}
}

// TestConnBannerInstallHint checks that a failed connection reminds the
// user to install aria2, without printing a command.
func TestConnBannerInstallHint(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	a.conn = ConnFailed
	a.connErr = "exec: \"aria2c\": executable file not found in $PATH"
	tt := ui.NewTester(a.View, 1280, 800)
	if !tt.HasText("请确认已安装 aria2c") {
		t.Fatal("connection banner has no install hint")
	}
}
