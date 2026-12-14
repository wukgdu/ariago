package app

import (
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Palette is the colors of one appearance.
type Palette struct {
	Window, Card, Panel, Subtle, Border, BorderStrong s.Color
	Text, Muted, Faint                                s.Color
	Accent, AccentSoft, AccentText                    s.Color
	Danger, DangerSoft, Warning, WarningSoft          s.Color
	Sky, SkySoft                                      s.Color
	Track, Selection, Hover, Shadow                   s.Color
}

func lightPalette() Palette {
	return Palette{
		Window:       s.Hex("#FBFDFC"),
		Card:         s.Hex("#FFFFFF"),
		Panel:        s.Hex("#F7FBF9"),
		Subtle:       s.Hex("#F2F8F5"),
		Border:       s.Hex("#E7F0EC"),
		BorderStrong: s.Hex("#D5E5DF"),
		Text:         s.Hex("#16262F"),
		Muted:        s.Hex("#7C8E98"),
		Faint:        s.Hex("#A6B4BC"),
		Accent:       s.Hex("#10B981"),
		AccentSoft:   s.Hex("#EAF8F2"),
		AccentText:   s.Hex("#FFFFFF"),
		Danger:       s.Hex("#E5646E"),
		DangerSoft:   s.Hex("#FFEDEF"),
		Warning:      s.Hex("#B7791F"),
		WarningSoft:  s.Hex("#FFF6E4"),
		Sky:          s.Hex("#2B8FB8"),
		SkySoft:      s.Hex("#E8F4FA"),
		Track:        s.Hex("#E8F1ED"),
		Selection:    s.Hex("#EDF9F3"),
		Hover:        s.Hex("#F5FAF8"),
		Shadow:       s.RGBA(39, 75, 67, 0.10),
	}
}

func darkPalette() Palette {
	return Palette{
		Window:       s.Hex("#0E141B"),
		Card:         s.Hex("#151D26"),
		Panel:        s.Hex("#111922"),
		Subtle:       s.Hex("#18222D"),
		Border:       s.Hex("#24303D"),
		BorderStrong: s.Hex("#334354"),
		Text:         s.Hex("#E8EEF4"),
		Muted:        s.Hex("#8A9AA8"),
		Faint:        s.Hex("#63717E"),
		Accent:       s.Hex("#34D399"),
		AccentSoft:   s.Hex("#12352B"),
		AccentText:   s.Hex("#052019"),
		Danger:       s.Hex("#FF7A88"),
		DangerSoft:   s.Hex("#3A1B20"),
		Warning:      s.Hex("#F2C14E"),
		WarningSoft:  s.Hex("#332A15"),
		Sky:          s.Hex("#7CC7E8"),
		SkySoft:      s.Hex("#132C38"),
		Track:        s.Hex("#1E2A36"),
		Selection:    s.Hex("#16352C"),
		Hover:        s.Hex("#18222C"),
		Shadow:       s.RGBA(0, 0, 0, 0.35),
	}
}

func (a *App) dark() bool {
	switch a.cfg.Theme {
	case ThemeLight:
		return false
	case ThemeDark:
		return true
	default:
		return mygo.Theme.IsDark()
	}
}

func (a *App) palette() Palette {
	if a.dark() {
		return darkPalette()
	}
	return lightPalette()
}

// theme builds the MyGo theme for the current appearance.
func (a *App) theme() (*ui.Theme, Palette) {
	p := a.palette()
	var t *ui.Theme
	if a.dark() {
		t = ui.DarkTheme()
	} else {
		t = ui.LightTheme()
	}
	t.Background = p.Window
	t.Surface = p.Subtle
	t.SurfaceHover = p.Hover
	t.SurfacePressed = p.Border
	t.Border = p.Border
	t.Text = p.Text
	t.TextMuted = p.Muted
	t.Accent = p.Accent
	t.AccentHover = p.Accent
	t.AccentPressed = p.Accent
	t.AccentText = p.AccentText
	t.Danger = p.Danger
	t.Warning = p.Warning
	t.Success = p.Accent
	// Selection is the highlight of selected text, not a row's; the row
	// color above is too close to the fields to see.
	t.Selection = p.Accent.Alpha(0.35)
	t.Focus = p.Accent
	t.Radius = 10
	t.Spacing = 4
	t.FontSize = 13
	t.Inverse = p.Text
	t.InverseText = p.Window
	t.TooltipDelay = 500 * time.Millisecond
	return t, p
}

func (a *App) applyTheme() {
	c := ui.Current()
	t, _ := a.theme()
	c.SetTheme(t)
}
