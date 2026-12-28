package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSettingsSwitchBinding(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	cfg.Theme = ThemeLight
	cfg.CloseToTray = true
	a := New(cfg, "")
	a.settingsOpen.Set(true)
	a.settingsTab.Set("general")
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

func TestConfigTrimsSecret(t *testing.T) {
	def := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	cfg := def
	cfg.Secret = "  abc123\n"
	cfg.Normalize(def)
	if cfg.Secret != "abc123" {
		t.Fatalf("Secret = %q, want it trimmed", cfg.Secret)
	}
}

func TestRestoreDefaultSettings(t *testing.T) {
	dir := t.TempDir()
	cfg := DefaultConfig(dir, dir, dir)
	cfg.Split = 4
	cfg.Theme = ThemeDark
	cfg.HistoryLimit = 2000
	cfg.Port = 6999
	cfg.Secret = "abc"
	a := New(cfg, "")
	a.settings = cfg

	a.RestoreDefaultSettings()

	if a.settings.Split != 16 || a.settings.Theme != ThemeLight || a.settings.HistoryLimit != 500 {
		t.Fatalf("preferences were not restored: %+v", a.settings)
	}
	if a.settings.Port != 6999 || a.settings.Secret != "abc" || a.settings.DownloadDir != dir {
		t.Fatalf("connection or folders changed: %+v", a.settings)
	}
	if a.settingsMsg.Peek() == "" {
		t.Fatal("restoring said nothing in the dialog")
	}
}

func TestHistoryLimitValidation(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	for _, n := range []int{10, 6000} {
		c := cfg
		c.HistoryLimit = n
		if err := c.Validate(); err == nil {
			t.Errorf("HistoryLimit %d should not validate", n)
		}
	}
}

func TestTrayHintOnce(t *testing.T) {
	dir := t.TempDir()
	cfg := DefaultConfig(dir, dir, dir)
	path := filepath.Join(dir, "config.json")
	a := New(cfg, path)
	if !a.markTrayHint() {
		t.Fatal("the first hide should explain the tray")
	}
	if a.markTrayHint() {
		t.Fatal("the hint should not show twice")
	}
	loaded, err := LoadConfig(path, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !loaded.TrayHintShown {
		t.Fatal("trayHintShown was not saved")
	}
}

func TestSettingsApplyingState(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	a.settingsOpen.Set(true)
	a.settingsTab.Set("general")
	a.settingsBusy.Set(true)
	a.settingsMsg.Set("正在应用设置…")

	tt := ui.NewTester(a.View, 1280, 800)
	if !tt.HasText("正在应用设置…") {
		t.Fatal("the dialog does not say it is applying the settings")
	}
	if !tt.HasText("应用中…") {
		t.Fatal("the save button does not show the applying state")
	}
}

func TestConfigSaveOwnerOnlyAndAtomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	cfg := DefaultConfig(dir, dir, dir)
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := cfg.Save(path); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0o600 {
		t.Fatalf("config mode = %o, want 600", st.Mode().Perm())
	}
}

func TestGlobalOptionsIncludeDownloadDefaults(t *testing.T) {
	dir := t.TempDir()
	cfg := DefaultConfig(dir, dir, dir)
	cfg.Split = 8
	cfg.MaxConnPerSrv = 4
	cfg.MinSplitSize = "2M"
	opts := cfg.GlobalOptions()
	for k, want := range map[string]string{
		"dir": dir, "split": "8", "max-connection-per-server": "4", "min-split-size": "2097152",
	} {
		if opts[k] != want {
			t.Errorf("GlobalOptions[%q] = %v, want %q", k, opts[k], want)
		}
	}
}

func TestHistoryLimitAppliedOnSave(t *testing.T) {
	dir := t.TempDir()
	cfg := DefaultConfig(dir, dir, dir)
	cfg.HistoryLimit = 100
	a := New(cfg, filepath.Join(dir, "config.json"))
	for i := 0; i < 60; i++ {
		a.hist.Record(HistoryEntry{GID: string(rune('a'+i%26)) + string(rune('0'+i/26)), Name: "x", Status: "complete"})
	}
	cfg.HistoryLimit = 50
	if err := a.saveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if got := len(a.hist.Entries()); got != 50 {
		t.Fatalf("history entries = %d, want 50", got)
	}
}

func TestIndexOfMissingLabel(t *testing.T) {
	if got := indexOf(fileAllocLabels, "unknown"); got != -1 {
		t.Fatalf("indexOf missing = %d, want -1", got)
	}
	if got := pickValue(fileAllocValues, -1, "fallback"); got != "fallback" {
		t.Fatalf("pickValue fallback = %q", got)
	}
}

func TestBasicGlobalOptionsOmitsDownloadDefaults(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	base := cfg.BasicGlobalOptions()
	for _, key := range []string{"dir", "split", "max-connection-per-server", "min-split-size"} {
		if _, ok := base[key]; ok {
			t.Errorf("BasicGlobalOptions should not include %q", key)
		}
	}
}

func TestAria2ConfSettingPersists(t *testing.T) {
	dir := t.TempDir()
	cfg := DefaultConfig(dir, dir, dir)
	cfg.Aria2Conf = "  /tmp/custom-aria2.conf  "
	cfg.Normalize(cfg)
	if cfg.Aria2Conf != "/tmp/custom-aria2.conf" {
		t.Fatalf("Aria2Conf = %q, want trimmed", cfg.Aria2Conf)
	}
	path := filepath.Join(dir, "config.json")
	if err := cfg.Save(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadConfig(path, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Aria2Conf != "/tmp/custom-aria2.conf" {
		t.Fatalf("loaded Aria2Conf = %q", loaded.Aria2Conf)
	}
}
