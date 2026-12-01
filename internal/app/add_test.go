package app

import (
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
	cfg.LastAddDir = saved
	a := New(cfg, "")
	if got := a.newAddForm().Dir; got != saved {
		t.Fatalf("Dir = %q, want the remembered %q", got, saved)
	}

	gone := cfg
	gone.LastAddDir = saved + "-moved"
	b := New(gone, "")
	if got := b.newAddForm().Dir; got != gone.DownloadDir {
		t.Fatalf("Dir = %q, want the download dir when the remembered one is gone", got)
	}
}

func TestRememberAddDir(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	dir := t.TempDir()
	a.rememberAddDir(dir)
	if got := a.configCopy().LastAddDir; got != dir {
		t.Fatalf("LastAddDir = %q, want %q", got, dir)
	}
}
