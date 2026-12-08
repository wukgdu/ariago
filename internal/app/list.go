package app

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

func (a *App) taskRow(c *ui.Context, t *Task, lr ui.ListRow, compact bool) {
	p := a.palette()
	bg := p.Card
	if lr.Selected() {
		bg = p.Selection
	} else if lr.Hovered() {
		bg = p.Hover
	}
	row := ui.Row(c).Height(76).FillWidth().PaddingX(10).Gap(8).Radius(12).
		Background(bg).Border(1, p.Border).AlignItems(ui.Center).TextColor(p.Text)
	if lr.Selected() {
		row.Border(1, p.Accent.Alpha(0.45))
	}
	row.ContextMenu(func(m *ui.Menu) {
		a.selected = t.GID
		switch t.Status {
		case "active", "waiting":
			if m.Item("暂停").Chosen() {
				a.PauseSelected()
			}
		case "paused":
			if m.Item("继续").Chosen() {
				a.ResumeSelected()
			}
		case "error", "complete":
			label := "重新下载"
			if t.Status == "complete" {
				label = "重新下载（保留原任务）"
			}
			if m.Item(label).Chosen() {
				a.RetrySelected()
			}
		}
		if t.Status == "active" || t.Status == "waiting" || t.Status == "paused" {
			if m.Item("修改参数并续传…").Chosen() {
				a.OpenEdit(t)
			}
		}
		if m.Item("打开文件").Chosen() {
			a.OpenSelected()
		}
		if m.Item("打开文件夹").Chosen() {
			a.ShowInFolder()
		}
		if m.Item("复制链接").Chosen() {
			a.CopySelected()
		}
		if m.Item("复制保存路径").Chosen() {
			a.CopyPath()
		}
		if t.Status == "waiting" || t.Status == "paused" {
			m.Separator()
			if m.Item("上移").Chosen() {
				a.MoveSelected(-1)
			}
			if m.Item("下移").Chosen() {
				a.MoveSelected(1)
			}
		}
		m.Separator()
		if m.Item("移除").Chosen() {
			a.RemoveSelected()
		}
	})
	row.Children(func() {
		a.iconTile(c, t, 34)

		ui.Column(c).Grow(1).MinWidth(110).Gap(2).Children(func() {
			ui.Text(c, t.Name).FontSize(13).Bold().TextColor(p.Text).SingleLine().Ellipsis("…").Tooltip(t.Name)
			sub := ui.Text(c, a.subtitle(t)).FontSize(11.5).TextColor(p.Muted).SingleLine().Ellipsis("…")
			if t.Status == "error" {
				sub = sub.Tooltip(t.ErrorDetail())
			}
		})

		if !compact {
			ui.Text(c, sizeText(t)).FontSize(12).TextColor(p.Muted).Width(70).TextAlign(ui.Center).SingleLine()
		}

		ui.Row(c).Width(160).Gap(6).AlignItems(ui.Center).Children(func() {
			track := p.Track
			bar := percentColor(p, t.Status)
			if t.Status == "error" {
				track = p.DangerSoft
			}
			ui.Progress(c, t.Progress()).Height(6).TextColor(bar).Background(track).Grow(1)
			ui.Text(c, percentText(t)).FontSize(10.5).TextColor(p.Muted).Width(44).TextAlign(ui.End).SingleLine()
		})

		if t.Status == "active" {
			ui.Text(c, speedOrDash(t.DownSpeed)).FontSize(12).Bold().TextColor(p.Accent).Width(80).TextAlign(ui.Center).SingleLine()
		} else {
			ui.Text(c, "—").FontSize(12).TextColor(p.Faint).Width(80).TextAlign(ui.Center).SingleLine()
		}

		if !compact {
			ui.Text(c, t.ETA()).FontSize(11.5).TextColor(p.Muted).Width(56).TextAlign(ui.Center).SingleLine()
		}

		a.statusPill(c, t)

		// A slot the width of the quick action keeps the row from moving
		// when it appears on hover.
		ui.Row(c).Size(22, 28).Center().Children(func() {
			if !lr.Hovered() {
				return
			}
			switch t.Status {
			case "active", "waiting":
				a.rowQuick(c, iconPause, "暂停", func() { a.quickToggle(t) })
			case "paused":
				a.rowQuick(c, iconPlay, "继续", func() { a.quickToggle(t) })
			}
		})

		ui.PopoverMenuButton(c, "⋯", func(m *ui.Menu) {
			a.selected = t.GID
			if m.Item("打开文件夹").Chosen() {
				a.ShowInFolder()
			}
			if m.Item("复制链接").Chosen() {
				a.CopySelected()
			}
			m.Separator()
			if m.Item("移除").Chosen() {
				a.RemoveSelected()
			}
		}).Width(20).Height(28).Padding(0).Background(ui.Transparent).Border(0, ui.Transparent).TextColor(p.Faint)
	})
}

// rowQuick draws a row's hover action as a small icon button.
func (a *App) rowQuick(c *ui.Context, svg *ui.SVG, tip string, fn func()) {
	p := a.palette()
	b := ui.ButtonBase(c).Size(22, 28).Padding(0).Radius(6).Tooltip(tip)
	b.OnClick(fn)
	b.Children(func() { icon(c, svg, 12, p.Muted) })
}

func (a *App) subtitle(t *Task) string {
	host := t.Host()
	if host == "" {
		host = "本地文件"
	}
	switch t.Status {
	case "active":
		if t.Connections > 0 {
			return fmt.Sprintf("%s · %d 个连接", host, t.Connections)
		}
	case "waiting":
		return host + " · 队列中"
	case "paused":
		return host + " · 已暂停"
	case "complete":
		text := host + " · 已完成"
		if !t.FinishedAt.IsZero() {
			text = host + " · " + TimeAgo(t.FinishedAt)
		}
		if t.Missing {
			text += " · 已移动或删除"
		}
		return text
	case "error":
		if label := t.ErrorLabel(); label != "" {
			return host + " · " + label
		}
		return host + " · 下载失败"
	}
	return host
}

func sizeText(t *Task) string {
	if t.Total <= 0 {
		return "—"
	}
	return FormatBytes(t.Total)
}

func percentText(t *Task) string {
	if t.Total <= 0 {
		return "0%"
	}
	return FormatPercent(t.Progress())
}
