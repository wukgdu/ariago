package app

import (
	"testing"

	s "github.com/egoist/mygo/style"
)

// TestTextSelectionVisible checks that selected text stands out from the
// field behind it: the row color is too close to the fields to use there.
func TestTextSelectionVisible(t *testing.T) {
	for _, theme := range []string{ThemeLight, ThemeDark} {
		cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
		cfg.Theme = theme
		a := New(cfg, "")
		th, p := a.theme()
		if th.Selection == p.Selection {
			t.Errorf("%s: text selection reuses the row color", theme)
		}
		bg := th.Surface
		diff := contrast(th.Selection.Over(bg), bg)
		if diff < 60 {
			t.Errorf("%s: selection differs from its field by %d, want at least 60", theme, diff)
		}
	}
}

func contrast(a, b s.Color) int {
	abs := func(v int) int {
		if v < 0 {
			return -v
		}
		return v
	}
	return abs(int(a.R)-int(b.R)) + abs(int(a.G)-int(b.G)) + abs(int(a.B)-int(b.B))
}
