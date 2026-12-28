package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestAddDialogFocusesURLs checks that the new-download dialog puts the
// caret in the link box, so a paste lands there without a click.
func TestAddDialogFocusesURLs(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	a.OpenAdd()

	tt := ui.NewTester(a.View, 1280, 800)
	tt.Type("https://example.com/file.iso")

	if a.add.URLs != "https://example.com/file.iso" {
		t.Fatalf("URLs = %q, want the typed text", a.add.URLs)
	}
}

func TestClipboardURLs(t *testing.T) {
	cases := []struct {
		name, text, want string
	}{
		{"link", "  https://example.com/a.iso\n", "https://example.com/a.iso"},
		{"several", "https://a.example/x\nftp://b.example/y", "https://a.example/x\nftp://b.example/y"},
		{"plain text", "hello world", ""},
		{"mixed", "https://example.com/a\nnot a link", ""},
		{"empty", "   ", ""},
	}
	for _, c := range cases {
		if got := clipboardURLs(c.text); got != c.want {
			t.Errorf("%s: clipboardURLs(%q) = %q, want %q", c.name, c.text, got, c.want)
		}
	}
}

func TestDropKnownURLs(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	a.tasks = []*Task{
		{GID: "1", Status: "waiting", Sources: []string{"https://EXAMPLE.com/a.iso"}},
		{GID: "2", Status: "complete", Sources: []string{"https://example.com/done.iso"}},
	}
	keep, skipped := a.dropKnownURLs([]string{
		"https://example.com/a.iso",
		"https://example.com/done.iso",
		"https://example.com/b.iso",
		"https://example.com/b.iso",
	})
	want := []string{"https://example.com/done.iso", "https://example.com/b.iso"}
	if !equalStrings(keep, want) {
		t.Fatalf("keep = %v, want %v", keep, want)
	}
	if skipped != 2 {
		t.Fatalf("skipped = %d, want 2", skipped)
	}
}

func TestAddDirDefault(t *testing.T) {
	saved := t.TempDir()
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	cfg.RecentDirs = []string{saved}
	a := New(cfg, "")
	if got := a.newAddForm().Dir; got != saved {
		t.Fatalf("Dir = %q, want the remembered %q", got, saved)
	}

	// The newest folder is gone: the next recent one that exists wins.
	gone := filepath.Join(t.TempDir(), "moved")
	cfg2 := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	cfg2.RecentDirs = []string{gone, saved}
	b := New(cfg2, "")
	if got := b.newAddForm().Dir; got != saved {
		t.Fatalf("Dir = %q, want the existing recent %q", got, saved)
	}

	// None of the recent folders exists: fall back to the download folder.
	cfg3 := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	cfg3.RecentDirs = []string{gone}
	c := New(cfg3, "")
	if got := c.newAddForm().Dir; got != cfg3.DownloadDir {
		t.Fatalf("Dir = %q, want the download dir when no recent one is there", got)
	}
}

func TestRememberAddDir(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	var dirs []string
	for i := 0; i < 4; i++ {
		dirs = append(dirs, t.TempDir())
		a.rememberAddDir(dirs[i])
	}
	want := []string{dirs[3], dirs[2], dirs[1]}
	if got := a.configCopy().RecentDirs; !equalStrings(got, want) {
		t.Fatalf("RecentDirs = %v, want the last three, newest first: %v", got, want)
	}
	if got := a.newAddForm().Dir; got != dirs[3] {
		t.Fatalf("Dir = %q, want the newest %q", got, dirs[3])
	}
}

func TestNormalizeRecentDirs(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	legacy := cfg
	legacy.RecentDirs = nil
	legacy.LastAddDir = "/data/moved"
	legacy.Normalize(cfg)
	if !equalStrings(legacy.RecentDirs, []string{"/data/moved"}) {
		t.Fatalf("RecentDirs = %v, want the legacy lastAddDir", legacy.RecentDirs)
	}
	if legacy.LastAddDir != "" {
		t.Fatalf("LastAddDir = %q, want it cleared after migrating", legacy.LastAddDir)
	}

	messy := cfg
	messy.RecentDirs = []string{" /a ", "", "/b", "/a", "/c", "/d"}
	messy.Normalize(cfg)
	if want := []string{"/a", "/b", "/c"}; !equalStrings(messy.RecentDirs, want) {
		t.Fatalf("RecentDirs = %v, want %v", messy.RecentDirs, want)
	}
}

// TestRecentDirsMenu checks that the drop-down lists the recent folders and
// choosing one fills the destination.
func TestRecentDirsMenu(t *testing.T) {
	base := t.TempDir()
	cfg := DefaultConfig(t.TempDir(), base, t.TempDir())
	for _, name := range []string{"Movies", "ISO", "Games"} {
		dir := filepath.Join(base, name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		cfg.RecentDirs = append(cfg.RecentDirs, dir)
	}
	a := New(cfg, "")
	a.OpenAdd()
	tt := ui.NewTester(a.View, 1280, 800)
	if err := tt.Click("最近"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	want := cfg.RecentDirs[2]
	if err := tt.Click(ShortPath(want)); err != nil {
		t.Fatal(err)
	}
	if a.add.Dir != want {
		t.Fatalf("Dir = %q after picking %q", a.add.Dir, want)
	}
}

func TestAddOptionsAuth(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	f := a.newAddForm()
	f.Proxy = " http://127.0.0.1:7890 "
	f.ProxyUser = "pu"
	f.ProxyPass = "pp"
	f.User = "hu"
	f.Pass = "hp"
	f.FTPUser = "fu"
	f.FTPPass = "fp"

	opts := a.addOptions(f, true)
	want := map[string]any{
		"all-proxy":        "http://127.0.0.1:7890",
		"all-proxy-user":   "pu",
		"all-proxy-passwd": "pp",
		"http-user":        "hu",
		"http-passwd":      "hp",
		"ftp-user":         "fu",
		"ftp-passwd":       "fp",
	}
	for k, v := range want {
		if opts[k] != v {
			t.Errorf("%s = %v, want %v", k, opts[k], v)
		}
	}

	empty := a.addOptions(a.newAddForm(), true)
	for _, k := range []string{"all-proxy-user", "all-proxy-passwd", "http-user", "http-passwd", "ftp-user", "ftp-passwd"} {
		if _, ok := empty[k]; ok {
			t.Errorf("empty form sets %s", k)
		}
	}
}

func TestAddOptionsRespectsPerServerSetting(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	cfg.MaxConnPerSrv = 4
	a := New(cfg, "")
	f := a.newAddForm()
	f.Split = 16
	if got := a.addOptions(f, true)["max-connection-per-server"]; got != "4" {
		t.Fatalf("max-connection-per-server = %v, want the configured 4", got)
	}

	f.MaxConn = 8
	if got := a.addOptions(f, true)["max-connection-per-server"]; got != "8" {
		t.Fatalf("max-connection-per-server = %v, want the task's 8", got)
	}
}

func TestAddOptionsTrimsDir(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	f := a.newAddForm()
	f.Dir = "  /tmp/downloads  "
	if got := a.addOptions(f, true)["dir"]; got != "/tmp/downloads" {
		t.Fatalf("dir = %q, want trimmed path", got)
	}
}

func TestSubmitAddRejectsSharedFilenameWithoutMirror(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	a.OpenAdd()
	a.addS.URLs.Set("https://example.com/a.iso\nhttps://example.com/b.iso")
	a.addS.Out.Set("same.iso")
	a.SubmitAdd()
	msg := a.addErr.Peek()
	if !strings.Contains(msg, "无法共用文件名") {
		t.Fatalf("addErr = %q, want shared filename explanation", msg)
	}
}
