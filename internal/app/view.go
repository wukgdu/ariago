package app

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var sortLabels = []string{"默认顺序", "按名称", "按大小", "按进度", "按速度"}

var filterLabels = []string{"全部", "下载中", "等待中", "已暂停", "已完成", "失败"}

// View is the main window's view.
func (a *App) View() {
	a.applyTheme()

	ui.Shortcut(ui.Cmd, ui.KeyF, func() {
		if a.searchEl.Valid() {
			a.searchEl.Focus()
		}
	})

	// The palette is made from the app's theme, so a theme change makes the
	// whole view anew while the signals it holds stay.
	ui.DynamicOn(func() int { return a.themeSeq.Get() }, func(int) {
		a.viewBody()
	})
}

func (a *App) viewBody() {
	c := ui.Current()
	dragOver := ui.NewSignal(false)
	ui.Watch(func() int { return a.toastSeq.Get() }, func(_, _ int) {
		if a.toast != "" {
			c.Toast(a.toast)
			a.toast = ""
		}
	})
	p := a.palette()
	root := ui.Column().
		Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(p.Window),
			s.BorderWidth(func() float32 {
				if dragOver.Get() {
					return 2
				}
				return 0
			}),
			s.BorderColor(p.Accent)).
		OnFileDrop(func(files []string) { a.HandleDroppedFiles(files) }).
		OnFileDragOver(func(over bool) { dragOver.Set(over) })
	root.Children(func() {
		a.header()
		a.toolbar()
		ui.Show(func() bool {
			a.rev.Get()
			return a.showPane
		}, func() {
			ui.SplitPercent(a.splitPct, func() {
				a.listPane()
			}, func() {
				a.detailPane()
			}).Reset(68).Style(s.Grow(1)).OnChange(func() {
				c := a.configCopy()
				c.SplitPercent = a.splitPct.Peek()
				a.setConfig(c)
			})
		}, func() {
			a.listPane()
		})
	})

	a.addDialog()
	a.settingsDialog()
	a.confirmDialog()
	ui.Watch(func() bool { return a.addOpen.Get() }, func(open, _ bool) {
		if !open {
			a.editGID = ""
		}
	})
}

// connVisual is the connection pill's look and label.
func (a *App) connVisual(p Palette) (bg, fg s.Color, label string) {
	bg, fg, label = p.AccentSoft, p.Accent, "正在连接…"
	switch a.conn {
	case ConnConnected:
		label = "本机 · 127.0.0.1:" + fmt.Sprint(a.cfg.Port)
	case ConnReconnecting:
		bg, fg, label = p.WarningSoft, p.Warning, "正在重连…"
	case ConnFailed:
		bg, fg, label = p.DangerSoft, p.Danger, "连接失败"
	}
	return
}

func (a *App) header() {
	p := a.palette()
	ui.Column().Style(s.Width(s.Fill), s.Background(p.Card)).Children(func() {
		ui.Row().Style(s.Height(54), s.Width(s.Fill), s.Padding(0, 20, 0, 20), s.Gap(10), s.Align(s.Center)).Children(func() {
			logo := ui.Row().Style(s.Width(30), s.Height(30), s.Align(s.Center), s.Justify(s.Center), s.Radius(9), ui.GradientFill(ui.LinearGradient{
				Angle: 135,
				Stops: []ui.GradientStop{
					{Color: s.Hex("#34D399"), At: 0},
					{Color: s.Hex("#10B981"), At: 0.55},
					{Color: s.Hex("#0D9488"), At: 1},
				},
			}))
			logo.Children(func() {
				icon(iconArrowDown, 17, p.AccentText)
			})
			ui.Text("AriaGo").Style(s.FontSize(17), s.FontWeight(s.Bold), s.TextColor(p.Text))
			ui.Text(func() string {
				a.rev.Get()
				return aria2Label(a.rpcVersion())
			}).Style(s.FontSize(11), s.TextColor(p.Faint)).Tooltip("来自本机 aria2 的版本")

			ui.Spacer()

			pill := ui.Row().Style(s.Padding(4, 10), s.Radius(999), s.Gap(6), s.Align(s.Center),
				s.Background(func() s.Color {
					a.rev.Get()
					bg, _, _ := a.connVisual(p)
					return bg
				}),
				s.BorderWidth(1),
				s.BorderColor(func() s.Color {
					a.rev.Get()
					_, fg, _ := a.connVisual(p)
					return fg.Alpha(0.25)
				}))
			pill.OnClick(func() { a.OpenSettingsTab("connection") })
			pill.Tooltip(func() string {
				a.rev.Get()
				return "RPC " + fmt.Sprintf("127.0.0.1:%d", a.cfg.Port)
			})
			pill.Children(func() {
				ui.Box().Style(s.Width(7), s.Height(7), s.Radius(999), s.Background(func() s.Color {
					a.rev.Get()
					_, fg, _ := a.connVisual(p)
					return fg
				}))
				ui.Text(func() string {
					a.rev.Get()
					_, _, label := a.connVisual(p)
					return label
				}).Style(s.FontSize(11), s.TextColor(func() s.Color {
					a.rev.Get()
					_, fg, _ := a.connVisual(p)
					return fg
				}), s.SingleLine(true))
			})

			ui.Text(func() string {
				a.rev.Get()
				down, _ := a.activeSpeed()
				return "↓ " + speedOrDash(down)
			}).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(p.Accent)).
				Tooltip("所有活动任务的实时总下载速度")
			ui.Text(func() string {
				a.rev.Get()
				_, up := a.activeSpeed()
				return "↑ " + speedOrDash(up)
			}).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(p.Sky)).
				Tooltip("所有活动任务的实时总上传速度")
		})
		ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(p.Border))
	})
}

func (a *App) toolbar() {
	p := a.palette()
	ui.Row().Style(s.Height(64), s.Width(s.Fill), s.Padding(0, 20, 0, 20), s.Gap(10), s.Align(s.Center), s.Background(p.Card)).Children(func() {
		ui.PrimaryButton("＋  新建任务").Style(s.Height(36), s.Padding(0, 14, 0, 14)).OnClick(a.OpenAdd)
		ui.Button("全部暂停").Style(s.Height(36)).OnClick(a.PauseAll)
		ui.Button("全部开始").Style(s.Height(36)).OnClick(a.ResumeAll)

		ui.Row().Style(s.Width(250), s.Height(36), s.Padding(0, 10, 0, 10), s.Gap(6), s.Align(s.Center), s.Background(p.Subtle), s.BorderWidth(1), s.BorderColor(p.Border), s.Radius(10)).Children(func() {
			icon(iconSearch, 14, p.Faint)
			ui.TextInput(a.query).Placeholder("搜索文件名或 URL").
				Style(s.Grow(1), s.Height(30), s.FontSize(12.5), s.Padding(0, 0, 0, 0), s.Background(s.Transparent), s.BorderWidth(0), s.BorderColor(s.Transparent)).
				Label("搜索任务").
				Ref(&a.searchEl).
				OnChange(func() { a.pickFirstVisible() })
			ui.Show(func() bool { return a.query.Get() != "" }, func() {
				ui.Button("✕").Style(s.Width(20), s.Height(20), s.Padding(0), s.Background(s.Transparent), s.BorderWidth(0), s.BorderColor(s.Transparent), s.TextColor(p.Faint)).OnClick(func() {
					a.query.Set("")
					a.pickFirstVisible()
				})
			})
		})

		ui.Spacer()

		ui.Button("设置").Style(s.Height(36)).OnClick(a.OpenSettings)
	})
}

func (a *App) filterBar() {
	p := a.palette()
	countText := func(i int) func() string {
		return func() string {
			a.rev.Get()
			counts := []int{}
			all, active, waiting, paused, complete, failed := a.counts()
			counts = append(counts, all, active, waiting, paused, complete, failed)
			return fmt.Sprintf("%s %d", filterLabels[i], counts[i])
		}
	}
	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(p.Border))
		ui.Row().Style(s.Height(42), s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Row().Style(s.Gap(2), s.Height(30)).Children(func() {
				for i := range filterLabels {
					i := i
					b := ui.Button(countText(i)).Style(s.Height(30), s.Padding(0, 10, 0, 10), s.Radius(7),
						s.Background(func() s.Color {
							if a.filter.Get() == i {
								return p.AccentSoft
							}
							return s.Transparent
						}),
						s.TextColor(func() s.Color {
							if a.filter.Get() == i {
								return p.Accent
							}
							return p.Muted
						}))
					b.OnClick(func() {
						a.filter.Set(i)
						a.pickFirstVisible()
					})
				}
			})
			ui.Show(func() bool {
				a.rev.Get()
				complete := 0
				for _, t := range a.tasks {
					if t.Status == "complete" {
						complete++
					}
				}
				return a.filter.Get() == int(FilterComplete) && complete > 0
			}, func() {
				ui.Button("清空已完成").Style(s.Height(30)).OnClick(a.ClearFinished)
			})
			ui.Spacer()
			ui.Text(func() string {
				a.rev.Get()
				_, active, waiting, _, _, _ := a.counts()
				return fmt.Sprintf("队列 %d / %d", active+waiting, a.cfg.MaxConcurrent)
			}).Style(s.FontSize(10.5), s.TextColor(p.Muted))
			ui.Select(a.sortLabel, sortLabels).Style(s.Width(110), s.Height(30)).OnChange(func() {
				a.setSort(a.sortLabel.Peek(), a.sortDesc.Peek())
			})
			ui.Show(func() bool {
				a.rev.Get()
				return sortModeOf(a.sortLabel.Get()) != SortDefault
			}, func() {
				tip := func() string {
					if a.sortDesc.Get() {
						return "降序，点击切换为升序"
					}
					return "升序，点击切换为降序"
				}
				ui.Button(func() string {
					if a.sortDesc.Get() {
						return "↓"
					}
					return "↑"
				}).Style(s.Width(30), s.Height(30), s.Padding(0)).Tooltip(tip).OnClick(func() {
					a.setSort(a.sortLabel.Peek(), !a.sortDesc.Peek())
				})
			})
		})
	})
}

func (a *App) listPane() {
	p := a.palette()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(p.Window), s.Padding(12, 16, 6, 16), s.Gap(6)).Children(func() {
		ui.Show(func() bool {
			a.rev.Get()
			return a.conn != ConnConnected
		}, func() {
			a.connBanner()
		})
		c := ui.Current()
		ui.DynamicOn(func() bool {
			return c.Size().Get().Width < 1140
		}, func(compact bool) {
			a.listContent(compact)
		})
	})
}

func (a *App) listContent(compact bool) {
	p := a.palette()
	visible := ui.NewMemoFunc(func() []*Task { return a.visibleTasks() }, func(a, b []*Task) bool { return false })
	scrolls := true
	a.listHeader(compact, scrolls)
	ui.Show(func() bool { return len(visible.Get()) == 0 }, func() {
		a.emptyState()
		a.filterBar()
	}, func() {
		list := ui.List(visible, func(t *Task) string { return t.GID }, func(t *Task, lr ui.ListRow) {
			a.taskRow(t, lr, compact)
		})
		list.TrackScroll(a.listScroll)
		list.Style(s.Grow(1), s.GapY(6), s.Padding(func() s.Edges {
			if a.listScroll.MaxY() > 0 {
				return s.Pad(0, scrollbarGutter, 0, 0)
			}
			return s.Pad(0)
		})).
			Select(a.selected).
			SelectMany(a.sel).
			RowLabel(func(t *Task) string { return t.Name })
		list.OnActivate(func(t *Task) {
			a.selected.Set(t.GID)
			a.sel.Clear()
			a.sel.Add(t.GID)
			a.OpenSelected()
		})
		a.listEl = list
		ui.Watch(func() int { return a.rev.Get() }, func(_, _ int) {
			gid := a.reveal.Peek()
			if gid == "" || a.listEl == nil {
				return
			}
			vs := a.visibleTasks()
			if idx := indexOfTask(vs, gid); idx >= 0 {
				a.selected.Set(gid)
				a.autoPicked = true
				a.sel.Clear()
				a.sel.Add(gid)
				a.listEl.ScrollTo(idx, s.Start)
				a.reveal.Set("")
			}
		})

		ui.Show(func() bool { return a.sel.Len() > 1 }, func() {
			ui.Row().Style(s.Height(34), s.Width(s.Fill), s.Padding(0, 10, 0, 10), s.Gap(6), s.Align(s.Center), s.Background(p.AccentSoft), s.Radius(9)).Children(func() {
				p := a.palette()
				ui.Text(func() string { return fmt.Sprintf("已选 %d 项", a.sel.Len()) }).Style(s.FontSize(11.5), s.FontWeight(s.Bold), s.TextColor(p.Accent))
				ui.Spacer()
				ui.Button("暂停").Style(s.Height(26)).OnClick(a.PauseSelected)
				ui.Button("继续").Style(s.Height(26)).OnClick(a.ResumeSelected)
				ui.Button("移除").Style(s.Height(26), s.TextColor(p.Danger), s.BorderWidth(1), s.BorderColor(p.Danger.Alpha(0.35))).OnClick(a.RemoveSelected)
			})
		})

		a.filterBar()
	})
}

// scrollbarGutter is the width the overlay scroll bar takes at the list's
// right edge: a 6 DIP thumb with 3 DIPs on either side.
const scrollbarGutter float32 = 12

func (a *App) listHeader(compact, scrolls bool) {
	p := a.palette()
	right := float32(10)
	if scrolls {
		right += scrollbarGutter
	}
	ui.Row().Style(s.Height(28), s.Width(s.Fill), s.Padding(0, right, 0, 10), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Box().Style(s.Width(34), s.Height(1))
		ui.Text("名称").Style(s.FontSize(10.5), s.TextColor(p.Faint), s.Grow(1))
		if !compact {
			a.headerText("大小", 70)
		}
		ui.Text("进度").Style(s.FontSize(10.5), s.TextColor(p.Faint), s.Width(160), s.TextAlign(s.Center))
		ui.Text("速度").Style(s.FontSize(10.5), s.TextColor(p.Faint), s.Width(80), s.TextAlign(s.Center))
		if !compact {
			a.headerText("剩余", 56)
		}
		ui.Text("状态").Style(s.FontSize(10.5), s.TextColor(p.Faint), s.Width(60), s.TextAlign(s.Center))
		// The rows leave a slot for the hover action before the menu.
		ui.Box().Style(s.Width(22), s.Height(1))
		ui.Box().Style(s.Width(20), s.Height(1))
	})
}

func (a *App) headerText(label string, width float32) {
	p := a.palette()
	ui.Text(label).Style(s.FontSize(10.5), s.TextColor(p.Faint), s.Width(width), s.TextAlign(s.Center))
}

func (a *App) emptyState() {
	p := a.palette()
	ui.Column().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Width(64), s.Height(64), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(p.AccentSoft)).Children(func() {
			icon(iconArrowDown, 28, p.Accent)
		})
		ui.Show(func() bool {
			return a.query.Get() != "" || a.filter.Get() != int(FilterAll)
		}, func() {
			ui.Text("没有匹配的任务").Style(s.FontSize(16), s.FontWeight(s.Bold), s.TextColor(p.Text))
			ui.Text("换个关键词，或者切换到全部任务").Style(s.FontSize(12), s.TextColor(p.Muted))
			ui.Button("查看全部").OnClick(func() {
				a.query.Set("")
				a.filter.Set(int(FilterAll))
				a.pickFirstVisible()
			})
		}, func() {
			ui.Text("还没有下载任务").Style(s.FontSize(16), s.FontWeight(s.Bold), s.TextColor(p.Text))
			ui.Text("把链接或 Metalink 文件拖进来，或点击下面的按钮").Style(s.FontSize(12), s.TextColor(p.Muted))
			ui.PrimaryButton("＋  新建任务").OnClick(a.OpenAdd)
		})
	})
}

func (a *App) connBanner() {
	p := a.palette()
	bg := func() s.Color {
		a.rev.Get()
		switch a.conn {
		case ConnFailed:
			return p.DangerSoft
		case ConnReconnecting:
			return p.WarningSoft
		}
		return p.WarningSoft
	}
	fg := func() s.Color {
		a.rev.Get()
		if a.conn == ConnFailed {
			return p.Danger
		}
		return p.Warning
	}
	text := func() string {
		a.rev.Get()
		text := "正在连接 aria2…"
		if a.conn == ConnFailed {
			text = "无法连接 aria2，请确认已安装 aria2c"
		} else if a.conn == ConnReconnecting {
			text = "连接中断，正在重试…"
		}
		if a.connErr != "" {
			text += "：" + a.connErr
		}
		return text
	}
	ui.Row().Style(s.Padding(8, 12), s.Radius(10), s.Background(bg), s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Box().Style(s.Width(7), s.Height(7), s.Radius(999), s.Background(fg))
		ui.Text(text).Style(s.FontSize(11.5), s.TextColor(fg), s.SingleLine(true), s.Ellipsis("…"), s.Grow(1)).Tooltip(func() string {
			a.rev.Get()
			return a.connErr
		})
		ui.Button("设置").Style(s.Height(28)).OnClick(func() { a.OpenSettingsTab("connection") })
		ui.Button("重试").Style(s.Height(28)).OnClick(a.Reconnect)
	})
}

func (a *App) pickFirstVisible() {
	a.sel.Clear()
	visible := a.visibleTasks()
	if len(visible) > 0 {
		a.selected.Set(visible[0].GID)
		a.autoPicked = true
	} else {
		a.selected.Set("")
	}
}

// focusRow makes a row the one actions act on, keeping a multiple
// selection that already holds it.
func (a *App) focusRow(gid string) {
	a.selected.Set(gid)
	if !a.sel.Has(gid) {
		a.sel.Clear()
		a.sel.Add(gid)
	}
	a.autoPicked = true
}

func indexOfTask(tasks []*Task, gid string) int {
	for i, t := range tasks {
		if t.GID == gid {
			return i
		}
	}
	return -1
}

func sortModeOf(label string) SortMode {
	for i, s := range sortLabels {
		if s == label {
			return SortMode(i)
		}
	}
	return SortDefault
}

func isSortLabel(label string) bool {
	for _, s := range sortLabels {
		if s == label {
			return true
		}
	}
	return false
}

// setSort applies a sort choice and keeps it for the next launch.
func (a *App) setSort(label string, desc bool) {
	a.sortLabel.Set(label)
	a.sortDesc.Set(desc)
	c := a.configCopy()
	c.Sort = label
	c.SortDesc = desc
	a.setConfig(c)
	a.bump()
}

func (a *App) activeSpeed() (down, up int64) {
	for _, t := range a.tasks {
		if t.Status == "active" && !t.History {
			down += t.DownSpeed
			up += t.UpSpeed
		}
	}
	return down, up
}

func aria2Label(version string) string {
	if version == "" {
		return "aria2"
	}
	return "aria2 " + version
}

func speedOrDash(n int64) string {
	if n <= 0 {
		return "—"
	}
	return FormatSpeed(n)
}

func statusColors(p Palette, t *Task) (fg, bg s.Color) {
	if t == nil {
		return p.Muted, p.Subtle
	}
	fg, bg = p.Muted, p.Subtle
	switch t.Status {
	case "active":
		fg, bg = p.Accent, p.AccentSoft
	case "waiting":
		fg, bg = p.Warning, p.WarningSoft
	case "paused":
		fg, bg = p.Muted, p.Subtle
	case "complete":
		fg, bg = p.Accent, p.AccentSoft
	case "error":
		fg, bg = p.Danger, p.DangerSoft
	}
	return
}

func (a *App) statusPill(get func() *Task) ui.Element {
	p := a.palette()
	return ui.Row().Style(s.Width(60), s.Justify(s.Center)).Children(func() {
		ui.Row().Style(s.Padding(3, 9), s.Radius(999), s.Background(func() s.Color {
			_, bg := statusColors(p, get())
			return bg
		})).Children(func() {
			ui.Text(func() string {
				t := get()
				if t == nil {
					return ""
				}
				return t.StatusLabel()
			}).Style(s.FontSize(11), s.TextColor(func() s.Color {
				fg, _ := statusColors(p, get())
				return fg
			}), s.SingleLine(true))
		})
	})
}

func (a *App) taskText(gid string, fn func(*Task) string) func() string {
	return func() string {
		a.rev.Get()
		if t := a.byGID[gid]; t != nil {
			return fn(t)
		}
		return ""
	}
}

func (a *App) taskColor(gid string, fn func(*Task) s.Color) func() s.Color {
	return func() s.Color {
		a.rev.Get()
		if t := a.byGID[gid]; t != nil {
			return fn(t)
		}
		return a.palette().Muted
	}
}

func (a *App) iconTile(t *Task, size float32) ui.Element {
	base := fileColor(t.Name)
	return ui.Row().Style(s.Width(size), s.Height(size), s.Align(s.Center), s.Justify(s.Center), s.Radius(size*0.28), s.Background(base.Alpha(0.14))).Children(func() {
		icon(iconFile, size*0.48, base)
	})
}

func fileColor(name string) s.Color {
	n := strings.ToLower(name)
	switch {
	case strings.HasSuffix(n, ".iso"), strings.HasSuffix(n, ".img"):
		return s.Hex("#F0874A")
	case strings.HasSuffix(n, ".pdf"):
		return s.Hex("#E5646E")
	case strings.HasSuffix(n, ".zip"), strings.HasSuffix(n, ".7z"), strings.HasSuffix(n, ".gz"),
		strings.HasSuffix(n, ".xz"), strings.HasSuffix(n, ".tar"), strings.HasSuffix(n, ".bz2"):
		return s.Hex("#9575E8")
	case strings.HasSuffix(n, ".deb"), strings.HasSuffix(n, ".rpm"), strings.HasSuffix(n, ".exe"),
		strings.HasSuffix(n, ".msi"), strings.HasSuffix(n, ".appimage"):
		return s.Hex("#5B8DEF")
	default:
		return s.Hex("#2DAEC7")
	}
}

func percentColor(p Palette, status string) s.Color {
	switch status {
	case "error":
		return p.Danger
	case "paused":
		return p.Muted
	case "complete":
		return p.Accent
	default:
		return p.Accent
	}
}
