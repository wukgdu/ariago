package app

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// Palette is the colors of one appearance.
type Palette struct {
	Window, Card, Panel, Subtle, Border, BorderStrong ui.Color
	Text, Muted, Faint                                ui.Color
	Accent, AccentSoft, AccentText                    ui.Color
	Danger, DangerSoft, Warning, WarningSoft          ui.Color
	Sky, SkySoft                                      ui.Color
	Track, Selection, Hover, Shadow                   ui.Color
}

func lightPalette() Palette {
	return Palette{
		Window:       ui.Hex("#FBFDFC"),
		Card:         ui.Hex("#FFFFFF"),
		Panel:        ui.Hex("#F7FBF9"),
		Subtle:       ui.Hex("#F2F8F5"),
		Border:       ui.Hex("#E7F0EC"),
		BorderStrong: ui.Hex("#D5E5DF"),
		Text:         ui.Hex("#16262F"),
		Muted:        ui.Hex("#7C8E98"),
		Faint:        ui.Hex("#A6B4BC"),
		Accent:       ui.Hex("#10B981"),
		AccentSoft:   ui.Hex("#EAF8F2"),
		AccentText:   ui.Hex("#FFFFFF"),
		Danger:       ui.Hex("#E5646E"),
		DangerSoft:   ui.Hex("#FFEDEF"),
		Warning:      ui.Hex("#B7791F"),
		WarningSoft:  ui.Hex("#FFF6E4"),
		Sky:          ui.Hex("#2B8FB8"),
		SkySoft:      ui.Hex("#E8F4FA"),
		Track:        ui.Hex("#E8F1ED"),
		Selection:    ui.Hex("#EDF9F3"),
		Hover:        ui.Hex("#F5FAF8"),
		Shadow:       ui.RGBA(39, 75, 67, 0.10),
	}
}

func darkPalette() Palette {
	return Palette{
		Window:       ui.Hex("#0E141B"),
		Card:         ui.Hex("#151D26"),
		Panel:        ui.Hex("#111922"),
		Subtle:       ui.Hex("#18222D"),
		Border:       ui.Hex("#24303D"),
		BorderStrong: ui.Hex("#334354"),
		Text:         ui.Hex("#E8EEF4"),
		Muted:        ui.Hex("#8A9AA8"),
		Faint:        ui.Hex("#63717E"),
		Accent:       ui.Hex("#34D399"),
		AccentSoft:   ui.Hex("#12352B"),
		AccentText:   ui.Hex("#052019"),
		Danger:       ui.Hex("#FF7A88"),
		DangerSoft:   ui.Hex("#3A1B20"),
		Warning:      ui.Hex("#F2C14E"),
		WarningSoft:  ui.Hex("#332A15"),
		Sky:          ui.Hex("#7CC7E8"),
		SkySoft:      ui.Hex("#132C38"),
		Track:        ui.Hex("#1E2A36"),
		Selection:    ui.Hex("#16352C"),
		Hover:        ui.Hex("#18222C"),
		Shadow:       ui.RGBA(0, 0, 0, 0.35),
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

func (a *App) applyTheme(c *ui.Context) {
	t, _ := a.theme()
	c.SetTheme(t)
}
