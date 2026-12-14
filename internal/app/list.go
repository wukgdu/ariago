package app

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) taskRow(t *Task, lr ui.ListRow, compact bool) {
	p := a.palette()
	hovered := ui.NewSignal(false)
	row := ui.Row().Style(s.Height(76), s.Width(s.Fill), s.Padding(0, 10, 0, 10), s.Gap(8), s.Radius(12),
		s.Background(func() s.Color {
			if lr.Selected() {
				return p.Selection
			}
			if hovered.Get() {
				return p.Hover
			}
			return p.Card
		}),
		s.BorderWidth(1),
		s.BorderColor(func() s.Color {
			if lr.Selected() {
				return p.Accent.Alpha(0.45)
			}
			return p.Border
		}),
		s.Align(s.Center), s.TextColor(p.Text))
	row.OnHover(func(in bool) { hovered.Set(in) })
	row.ContextMenu(func(m *ui.Menu) {
		switch t.Status {
		case "active", "waiting":
			m.Item("暂停").OnClick(func() {
				a.PauseSelected()
			})
		case "paused":
			m.Item("继续").OnClick(func() {
				a.ResumeSelected()
			})
		case "error", "complete":
			label := "重新下载"
			if t.Status == "complete" {
				label = "重新下载（保留原任务）"
			}
			m.Item(label).OnClick(func() {
				a.RetrySelected()
			})
		}
		if t.Status == "active" || t.Status == "waiting" || t.Status == "paused" {
			m.Item("修改参数并续传…").OnClick(func() {
				a.OpenEdit(t)
			})
		}
		m.Item("打开文件").OnClick(func() {
			a.OpenSelected()
		})
		m.Item("打开文件夹").OnClick(func() {
			a.ShowInFolder()
		})
		m.Item("复制链接").OnClick(func() {
			a.CopySelected()
		})
		m.Item("复制保存路径").OnClick(func() {
			a.CopyPath()
		})
		if t.Status == "waiting" || t.Status == "paused" {
			m.Separator()
			m.Item("上移").OnClick(func() {
				a.MoveSelected(-1)
			})
			m.Item("下移").OnClick(func() {
				a.MoveSelected(1)
			})
		}
		m.Separator()
		m.Item("移除").OnClick(func() {
			a.RemoveSelected()
		})
	})
	row.Children(func() {
		gid := t.GID
		name := a.taskText(gid, func(t *Task) string { return t.Name })
		a.iconTile(t, 34)

		ui.Column().Style(s.Grow(1), s.MinWidth(110), s.Gap(2)).Children(func() {
			ui.Text(name).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(p.Text), s.SingleLine(true), s.Ellipsis("…")).Tooltip(name)
			ui.Text(a.taskText(gid, a.subtitle)).
				Style(s.FontSize(11.5), s.TextColor(p.Muted), s.SingleLine(true), s.Ellipsis("…")).
				Tooltip(func() string {
					a.rev.Get()
					if t.Status == "error" {
						return t.ErrorDetail()
					}
					return ""
				})
		})

		if !compact {
			ui.Text(a.taskText(gid, sizeText)).Style(s.FontSize(12), s.TextColor(p.Muted), s.Width(70), s.TextAlign(s.Center), s.SingleLine(true))
		}

		ui.Row().Style(s.Width(160), s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.ProgressBar(func() float64 {
				a.rev.Get()
				return t.Progress()
			}).Style(s.Height(6),
				s.TextColor(func() s.Color {
					a.rev.Get()
					return percentColor(p, t.Status)
				}),
				s.Background(func() s.Color {
					a.rev.Get()
					if t.Status == "error" {
						return p.DangerSoft
					}
					return p.Track
				}),
				s.Grow(1))
			ui.Text(a.taskText(gid, percentText)).Style(s.FontSize(10.5), s.TextColor(p.Muted), s.Width(44), s.TextAlign(s.End), s.SingleLine(true))
		})

		ui.Text(func() string {
			a.rev.Get()
			if t.Status == "active" {
				return speedOrDash(t.DownSpeed)
			}
			return "—"
		}).Style(s.FontSize(12), s.FontWeight(s.Bold),
			s.TextColor(func() s.Color {
				a.rev.Get()
				if t.Status == "active" {
					return p.Accent
				}
				return p.Faint
			}),
			s.Width(80), s.TextAlign(s.Center), s.SingleLine(true))

		if !compact {
			ui.Text(a.taskText(gid, func(t *Task) string { return t.ETA() })).Style(s.FontSize(11.5), s.TextColor(p.Muted), s.Width(56), s.TextAlign(s.Center), s.SingleLine(true))
		}

		a.statusPill(func() *Task {
			a.rev.Get()
			return t
		})

		// A slot the width of the quick action keeps the row from moving
		// when it appears on hover.
		ui.Row().Style(s.Width(22), s.Height(28), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Show(func() bool { return hovered.Get() }, func() {
				ui.DynamicOn(func() string {
					a.rev.Get()
					return t.Status
				}, func(status string) {
					switch status {
					case "active", "waiting":
						a.rowQuick(iconPause, "暂停", func() { a.quickToggle(t) })
					case "paused":
						a.rowQuick(iconPlay, "继续", func() { a.quickToggle(t) })
					}
				})
			})
		})

		more := ui.ButtonBase().Style(s.Width(20), s.Height(28), s.Padding(0), s.Background(s.Transparent), s.BorderWidth(0), s.BorderColor(s.Transparent), s.TextColor(p.Faint)).Label("更多操作")
		more.PopoverMenuButton(func(m *ui.Menu) {
			m.Item("打开文件夹").OnClick(func() {
				a.focusRow(t.GID)
				a.ShowInFolder()
			})
			m.Item("复制链接").OnClick(func() {
				a.focusRow(t.GID)
				a.CopySelected()
			})
			m.Separator()
			m.Item("移除").OnClick(func() {
				a.focusRow(t.GID)
				a.RemoveSelected()
			})
		})
		more.Children(func() {
			ui.Text("⋯").Style(s.FontSize(13))
		})
	})
}

// rowQuick draws a row's hover action as a small icon button.
func (a *App) rowQuick(svg *ui.SVG, tip string, fn func()) {
	p := a.palette()
	b := ui.ButtonBase().Style(s.Width(22), s.Height(28), s.Padding(0), s.Radius(6)).Tooltip(tip)
	b.OnClick(fn)
	b.Children(func() { icon(svg, 12, p.Muted) })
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
