package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

var sortLabels = []string{"默认顺序", "按名称", "按大小", "按进度", "按速度"}

var filterLabels = []string{"全部", "下载中", "等待中", "已暂停", "已完成", "失败"}

// View is the main window's view.
func (a *App) View(c *ui.Context) {
	a.applyTheme(c)
	p := a.palette()

	if a.toast != "" {
		c.Toast(a.toast)
		a.toast = ""
	}

	c.OnShortcut(ui.Cmd, ui.KeyF, func() { a.search.Focus(c) })

	root := ui.Column(c).Fill().Background(p.Window)
	if files := root.DroppedFiles(); len(files) > 0 {
		a.HandleDroppedFiles(files)
	}
	if root.FileDragOver() {
		root.Border(2, p.Accent)
	}
	root.Children(func() {
		a.header(c)
		a.toolbar(c)
		if a.showPane {
			split := ui.SplitPercent(c, &a.splitPct, func() {
				a.listPane(c)
			}, func() {
				a.detailPane(c)
			}).Grow(1).SplitReset(68)
			if split.Changed() {
				a.cfg.SplitPercent = a.splitPct
			}
		} else {
			a.listPane(c)
		}
	})

	a.addDialog(c)
	a.settingsDialog(c)
	a.confirmDialog(c)
	if !a.addOpen {
		a.editGID = ""
	}
}

func (a *App) header(c *ui.Context) {
	p := a.palette()
	ui.Column(c).FillWidth().Background(p.Card).Children(func() {
		ui.Row(c).Height(54).FillWidth().PaddingX(20).Gap(10).AlignItems(ui.Center).Children(func() {
			logo := ui.Row(c).Size(30, 30).Center().Radius(9).LinearGradient(ui.LinearGradient{
				Angle: 135,
				Stops: []ui.GradientStop{
					{Color: ui.Hex("#34D399"), At: 0},
					{Color: ui.Hex("#10B981"), At: 0.55},
					{Color: ui.Hex("#0D9488"), At: 1},
				},
			})
			logo.Children(func() {
				icon(c, iconArrowDown, 17, p.AccentText)
			})
			ui.Text(c, "AriaGo").FontSize(17).Bold().TextColor(p.Text)
			ui.Text(c, aria2Label(a.rpcVersion())).FontSize(11).TextColor(p.Faint).Tooltip("来自本机 aria2 的版本")

			ui.Spacer(c)

			connBg, connFg, dot := p.AccentSoft, p.Accent, p.Accent
			label := "正在连接…"
			switch a.conn {
			case ConnConnected:
				label = "本机 · 127.0.0.1:" + fmt.Sprint(a.cfg.Port)
			case ConnReconnecting:
				connBg, connFg, dot = p.WarningSoft, p.Warning, p.Warning
				label = "正在重连…"
			case ConnFailed:
				connBg, connFg, dot = p.DangerSoft, p.Danger, p.Danger
				label = "连接失败"
			}
			pill := ui.Row(c).Padding(4, 10).Radius(999).Background(connBg).Border(1, connFg.Alpha(0.25)).Gap(6).AlignItems(ui.Center)
			pill.OnClick(func() { a.OpenSettingsTab("connection") })
			pill.Tooltip("RPC " + fmt.Sprintf("127.0.0.1:%d", a.cfg.Port))
			pill.Children(func() {
				ui.Box(c).Size(7, 7).Radius(999).Background(dot)
				ui.Text(c, label).FontSize(11).TextColor(connFg).SingleLine()
			})

			down, up := a.activeSpeed()
			ui.Textf(c, "↓ %s", speedOrDash(down)).FontSize(12).Bold().TextColor(p.Accent).
				Tooltip("所有活动任务的实时总下载速度")
			ui.Textf(c, "↑ %s", speedOrDash(up)).FontSize(12).Bold().TextColor(p.Sky).
				Tooltip("所有活动任务的实时总上传速度")
		})
		ui.Box(c).Height(1).FillWidth().Background(p.Border)
	})
}

func (a *App) toolbar(c *ui.Context) {
	p := a.palette()
	ui.Row(c).Height(64).FillWidth().PaddingX(20).Gap(10).AlignItems(ui.Center).Background(p.Card).Children(func() {
		ui.PrimaryButton(c, "＋  新建任务").Height(36).PaddingX(14).OnClick(a.OpenAdd)
		ui.Button(c, "全部暂停").Height(36).OnClick(a.PauseAll)
		ui.Button(c, "全部开始").Height(36).OnClick(a.ResumeAll)

		ui.Row(c).Width(250).Height(36).PaddingX(10).Gap(6).AlignItems(ui.Center).
			Background(p.Subtle).Border(1, p.Border).Radius(10).Children(func() {
			icon(c, iconSearch, 14, p.Faint)
			input := ui.TextInput(c, &a.query).Placeholder("搜索文件名或 URL").Grow(1).Height(30).
				FontSize(12.5).PaddingX(0).Background(ui.Transparent).Border(0, ui.Transparent).
				Label("搜索任务")
			input.Bind(&a.search)
			if input.Changed() {
				a.pickFirstVisible()
			}
			if a.query != "" {
				ui.Button(c, "✕").Width(20).Height(20).Padding(0).Background(ui.Transparent).
					Border(0, ui.Transparent).TextColor(p.Faint).OnClick(func() {
					a.uiUpdate(func() {
						a.query = ""
						a.pickFirstVisible()
					})
				})
			}
		})

		ui.Spacer(c)

		ui.Button(c, "设置").Height(36).OnClick(a.OpenSettings)
	})
}

func (a *App) filterBar(c *ui.Context) {
	p := a.palette()
	all, active, waiting, paused, complete, failed := a.counts()
	labels := []string{
		fmt.Sprintf("%s %d", filterLabels[0], all),
		fmt.Sprintf("%s %d", filterLabels[1], active),
		fmt.Sprintf("%s %d", filterLabels[2], waiting),
		fmt.Sprintf("%s %d", filterLabels[3], paused),
		fmt.Sprintf("%s %d", filterLabels[4], complete),
		fmt.Sprintf("%s %d", filterLabels[5], failed),
	}
	ui.Column(c).FillWidth().Children(func() {
		ui.Box(c).Height(1).FillWidth().Background(p.Border)
		ui.Row(c).Height(42).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
			f := int(a.filter)
			if ui.Segmented(c, &f, labels...).Height(30).Changed() {
				a.filter = Filter(f)
				a.pickFirstVisible()
			}
			if a.filter == FilterComplete && complete > 0 {
				ui.Button(c, "清空已完成").Height(30).OnClick(a.ClearFinished)
			}
			ui.Spacer(c)
			ui.Textf(c, "队列 %d / %d", active+waiting, a.cfg.MaxConcurrent).FontSize(10.5).TextColor(p.Muted)
			if ui.Select(c, &a.sortLabel, sortLabels).Width(110).Height(30).Changed() {
				a.setSort(a.sortLabel, a.sortDesc)
			}
			if a.sortMode != SortDefault {
				label, tip := "↑", "升序，点击切换为降序"
				if a.sortDesc {
					label, tip = "↓", "降序，点击切换为升序"
				}
				ui.Button(c, label).Width(30).Height(30).Padding(0).Tooltip(tip).OnClick(func() {
					a.setSort(a.sortLabel, !a.sortDesc)
				})
			}
		})
	})
}

func (a *App) listPane(c *ui.Context) {
	p := a.palette()
	ui.Column(c).Fill().Background(p.Window).Padding(12, 16, 6, 16).Gap(6).Children(func() {
		if a.conn != ConnConnected {
			a.connBanner(c)
		}
		visible := a.visibleTasks()
		width, _ := c.Size()
		compact := width < 1140

		// The scroll bar overlays the list's right edge, so leave it a
		// gutter while the rows overflow.
		scrolls := a.listScrolls(len(visible))

		a.listHeader(c, compact, scrolls)

		if len(visible) == 0 {
			a.emptyState(c)
			a.filterBar(c)
			return
		}

		if idx := indexOfTask(visible, a.selected); idx >= 0 {
			a.cursor = idx
		} else {
			a.cursor = -1
		}
		if a.sel.Len() == 0 && a.selected != "" && a.byGID[a.selected] != nil {
			a.sel.Add(a.selected)
		}
		a.list.Selected = &a.cursor
		a.list.Selection = &a.sel
		a.list.Key = func(i int) any { return visible[i].GID }
		a.list.Label = func(i int) string { return visible[i].Name }

		list := ui.List(c, &a.list, len(visible)).Grow(1).GapY(6)
		if scrolls {
			list.Padding(0, scrollbarGutter, 0, 0)
		}
		list.Rows(func(row ui.ListRow) {
			a.taskRow(c, visible[row.Index], row, compact)
		})
		if a.reveal != "" {
			if idx := indexOfTask(visible, a.reveal); idx >= 0 {
				gid := a.reveal
				a.selected = gid
				a.cursor = idx
				a.autoPicked = true
				a.sel.Clear()
				a.sel.Add(gid)
				a.list.ScrollTo(idx, ui.Start)
				a.reveal = ""
			}
		}
		if list.Changed() {
			if a.cursor >= 0 && a.cursor < len(visible) {
				a.selected = visible[a.cursor].GID
				a.autoPicked = true
			}
		}
		if list.Submitted() {
			a.OpenSelected()
		}

		if n := a.sel.Len(); n > 1 {
			ui.Row(c).Height(34).FillWidth().PaddingX(10).Gap(6).AlignItems(ui.Center).
				Background(p.AccentSoft).Radius(9).Children(func() {
				ui.Textf(c, "已选 %d 项", n).FontSize(11.5).Bold().TextColor(p.Accent)
				ui.Spacer(c)
				ui.Button(c, "暂停").Height(26).OnClick(a.PauseSelected)
				ui.Button(c, "继续").Height(26).OnClick(a.ResumeSelected)
				ui.Button(c, "移除").Height(26).TextColor(p.Danger).
					Border(1, p.Danger.Alpha(0.35)).OnClick(a.RemoveSelected)
			})
		}

		a.filterBar(c)
	})
}

// scrollbarGutter is the width the overlay scroll bar takes at the list's
// right edge: a 6 DIP thumb with 3 DIPs on either side.
const scrollbarGutter float32 = 12

// listScrolls reports whether the list overflowed in the last frame, so
// this one leaves the scroll bar its gutter instead of running the rows
// under it.
func (a *App) listScrolls(n int) bool {
	if n == 0 {
		return false
	}
	first, last := a.list.Visible()
	if last < first {
		// Not laid out yet: the next frame knows.
		return false
	}
	return first > 0 || !a.list.AtEnd()
}

func (a *App) listHeader(c *ui.Context, compact, scrolls bool) {
	p := a.palette()
	right := float32(10)
	if scrolls {
		right += scrollbarGutter
	}
	ui.Row(c).Height(28).FillWidth().Padding(0, right, 0, 10).Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Size(34, 1)
		ui.Text(c, "名称").FontSize(10.5).TextColor(p.Faint).Grow(1)
		if !compact {
			ui.Text(c, "大小").FontSize(10.5).TextColor(p.Faint).Width(70).TextAlign(ui.Center)
		}
		ui.Text(c, "进度").FontSize(10.5).TextColor(p.Faint).Width(160).TextAlign(ui.Center)
		ui.Text(c, "速度").FontSize(10.5).TextColor(p.Faint).Width(80).TextAlign(ui.Center)
		if !compact {
			ui.Text(c, "剩余").FontSize(10.5).TextColor(p.Faint).Width(56).TextAlign(ui.Center)
		}
		ui.Text(c, "状态").FontSize(10.5).TextColor(p.Faint).Width(60).TextAlign(ui.Center)
		// The rows leave a slot for the hover action before the menu.
		ui.Box(c).Size(22, 1)
		ui.Box(c).Size(20, 1)
	})
}

func (a *App) emptyState(c *ui.Context) {
	p := a.palette()
	filtered := a.query != "" || a.filter != FilterAll
	ui.Column(c).Grow(1).Center().Gap(10).Children(func() {
		ui.Row(c).Size(64, 64).Center().Radius(999).Background(p.AccentSoft).Children(func() {
			icon(c, iconArrowDown, 28, p.Accent)
		})
		if filtered {
			ui.Text(c, "没有匹配的任务").FontSize(16).Bold().TextColor(p.Text)
			ui.Text(c, "换个关键词，或者切换到全部任务").FontSize(12).TextColor(p.Muted)
			ui.Button(c, "查看全部").OnClick(func() {
				a.query = ""
				a.filter = FilterAll
				a.pickFirstVisible()
			})
		} else {
			ui.Text(c, "还没有下载任务").FontSize(16).Bold().TextColor(p.Text)
			ui.Text(c, "把链接或 Metalink 文件拖进来，或点击下面的按钮").FontSize(12).TextColor(p.Muted)
			ui.PrimaryButton(c, "＋  新建任务").OnClick(a.OpenAdd)
		}
	})
}

func (a *App) connBanner(c *ui.Context) {
	p := a.palette()
	bg, fg := p.WarningSoft, p.Warning
	text := "正在连接 aria2…"
	if a.conn == ConnFailed {
		bg, fg = p.DangerSoft, p.Danger
		text = "无法连接 aria2，请确认已安装 aria2c"
	} else if a.conn == ConnReconnecting {
		text = "连接中断，正在重试…"
	}
	if a.connErr != "" {
		text += "：" + a.connErr
	}
	ui.Row(c).Padding(8, 12).Radius(10).Background(bg).Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Size(7, 7).Radius(999).Background(fg)
		ui.Text(c, text).FontSize(11.5).TextColor(fg).SingleLine().Ellipsis("…").Grow(1).Tooltip(a.connErr)
		ui.Button(c, "设置").Height(28).OnClick(func() { a.OpenSettingsTab("connection") })
		ui.Button(c, "重试").Height(28).OnClick(a.Reconnect)
	})
}

func (a *App) pickFirstVisible() {
	a.sel.Clear()
	visible := a.visibleTasks()
	if len(visible) > 0 {
		a.selected = visible[0].GID
		a.autoPicked = true
	} else {
		a.selected = ""
	}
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
	a.sortLabel = label
	a.sortMode = sortModeOf(label)
	a.sortDesc = desc
	c := a.configCopy()
	c.Sort = label
	c.SortDesc = desc
	a.setConfig(c)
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

func (a *App) statusPill(c *ui.Context, t *Task) ui.Element {
	p := a.palette()
	fg, bg := p.Muted, p.Subtle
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
	return ui.Row(c).Width(60).Justify(ui.Center).Children(func() {
		ui.Row(c).Padding(3, 9).Radius(999).Background(bg).Children(func() {
			ui.Text(c, t.StatusLabel()).FontSize(11).TextColor(fg).SingleLine()
		})
	})
}

func (a *App) iconTile(c *ui.Context, t *Task, size float32) ui.Element {
	base := fileColor(t.Name)
	return ui.Row(c).Size(size, size).Center().Radius(size * 0.28).Background(base.Alpha(0.14)).Children(func() {
		icon(c, iconFile, size*0.48, base)
	})
}

func fileColor(name string) ui.Color {
	n := strings.ToLower(name)
	switch {
	case strings.HasSuffix(n, ".iso"), strings.HasSuffix(n, ".img"):
		return ui.Hex("#F0874A")
	case strings.HasSuffix(n, ".pdf"):
		return ui.Hex("#E5646E")
	case strings.HasSuffix(n, ".zip"), strings.HasSuffix(n, ".7z"), strings.HasSuffix(n, ".gz"),
		strings.HasSuffix(n, ".xz"), strings.HasSuffix(n, ".tar"), strings.HasSuffix(n, ".bz2"):
		return ui.Hex("#9575E8")
	case strings.HasSuffix(n, ".deb"), strings.HasSuffix(n, ".rpm"), strings.HasSuffix(n, ".exe"),
		strings.HasSuffix(n, ".msi"), strings.HasSuffix(n, ".appimage"):
		return ui.Hex("#5B8DEF")
	default:
		return ui.Hex("#2DAEC7")
	}
}

func percentColor(p Palette, status string) ui.Color {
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
