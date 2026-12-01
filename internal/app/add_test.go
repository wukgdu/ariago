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
