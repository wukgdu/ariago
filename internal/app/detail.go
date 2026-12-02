package app

import (
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (a *App) detailPane(c *ui.Context) {
	p := a.palette()
	ui.Column(c).Fill().Background(p.Panel).Padding(18, 20).Gap(10).Children(func() {
		ui.Text(c, "任务详情").FontSize(10.5).TextColor(p.Faint)
		t := a.selectedTask()
		if t == nil {
			ui.Column(c).Fill().Center().Gap(10).Children(func() {
				ui.Row(c).Size(56, 56).Center().Radius(999).Background(p.AccentSoft).Children(func() {
					icon(c, iconFile, 24, p.Accent)
				})
				ui.Text(c, "选择一个任务").FontSize(14).Bold().TextColor(p.Text)
				ui.Text(c, "进度、速度、分片和文件信息会显示在这里").FontSize(11.5).TextColor(p.Muted)
			})
			return
		}

		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Spacer(c)
			gid := shorten(t.GID, 10)
			ui.Text(c, "GID "+gid).FontSize(10).TextColor(p.Faint).Tooltip("点击复制 GID").OnClick(func() {
				mygo.Clipboard.WriteText(t.GID)
				a.toastf("已复制 GID")
			})
		})

		ui.Scroll(c).Grow(1).Children(func() {
			a.detailContent(c, t)
		})
		ui.Box(c).Height(1).FillWidth().Background(p.Border)
		a.detailActions(c, t)
	})
}

func (a *App) detailContent(c *ui.Context, t *Task) {
	p := a.palette()
	ui.Column(c).FillWidth().Gap(12).Children(func() {
		ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
			a.iconTile(c, t, 44)
			ui.Column(c).Grow(1).Gap(4).Children(func() {
				ui.Text(c, t.Name).FontSize(15).Bold().TextColor(p.Text).Lines(1, 2).Ellipsis("…")
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					a.statusPill(c, t)
					ui.Text(c, a.detailMeta(t)).FontSize(11).TextColor(p.Muted).SingleLine().Ellipsis("…")
				})
			})
		})

		ui.Column(c).Gap(6).Children(func() {
			ui.Row(c).AlignItems(ui.End).Children(func() {
				ui.Text(c, bigPercent(t)).FontSize(30).Bold().TextColor(p.Text)
				ui.Spacer(c)
				ui.Text(c, detailSize(t)).FontSize(12).TextColor(p.Muted)
			})
			ui.Progress(c, t.Progress()).Height(8).TextColor(percentColor(p, t.Status)).Background(p.Track)
		})

		if t.Status == "complete" {
			ui.Row(c).Gap(10).Children(func() {
				a.statCard(c, "平均速度", speedOrDash(t.AverageSpeed()), p.Accent)
				a.statCard(c, "完成时间", t.FinishedTime(), p.Text)
			})
			a.checksumSection(c, t)
		}

		if t.Status == "error" {
			ui.Column(c).Padding(10, 12).Radius(8).Background(p.DangerSoft).Children(func() {
				ui.Text(c, t.ErrorDetail()).FontSize(11.5).TextColor(p.Danger).Lines(1, 4).Selectable()
			})
		}

		if t.Status != "complete" && t.Status != "error" {
			ui.Row(c).Gap(10).Children(func() {
				a.statCard(c, "速度", speedOrDash(t.DownSpeed), p.Accent)
				a.statCard(c, "剩余", t.ETA(), p.Text)
				a.statCard(c, "当前连接", fmt.Sprint(t.Connections), p.Text).
					Tooltip("当前活动连接数，不是上限；aria2 会复用连接，数量可能下降")
			})
		}

		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			icon(c, iconFolder, 13, p.Faint)
			ui.Text(c, "保存至").FontSize(10.5).TextColor(p.Faint)
			ui.Text(c, ShortPath(t.Dir)).FontSize(11).TextColor(p.Text).Grow(1).TextAlign(ui.End).SingleLine().Ellipsis("…").Tooltip(t.Dir)
		})

		if len(a.speedHist[t.GID]) > 1 || t.Status == "active" {
			ui.Column(c).Gap(4).Children(func() {
				ui.Row(c).Children(func() {
					ui.Text(c, "最近 30 秒速度").FontSize(10).TextColor(p.Faint).LetterSpacing(0.4)
					ui.Spacer(c)
					if pts := recentSpeeds(a.speedHist[t.GID]); len(pts) > 0 {
						ui.Textf(c, "峰值 %s", FormatSpeed(maxInt64(pts))).FontSize(10).TextColor(p.Faint)
					}
				})
				a.speedChart(c, t)
			})
		}

		a.segmentSection(c, t)

		if len(t.Files) > 0 {
			ui.Column(c).Gap(2).Children(func() {
				ui.Text(c, "文件").FontSize(10).TextColor(p.Faint).LetterSpacing(0.4)
				shown := t.Files
				if len(shown) > 3 {
					shown = shown[:3]
				}
				for _, f := range shown {
					name := filepath.Base(f.Path)
					if name == "." || name == "" {
						name = t.Name
					}
					ui.Row(c).Height(28).Gap(8).AlignItems(ui.Center).Children(func() {
						icon(c, iconFile, 13, p.Faint)
						ui.Text(c, name).FontSize(11).TextColor(p.Text).Grow(1).SingleLine().Ellipsis("…")
						ui.Text(c, FormatBytes(statusFileLength(f.Length))).FontSize(10).TextColor(p.Faint)
					})
				}
				if len(t.Files) > 3 {
					ui.Textf(c, "还有 %d 个文件", len(t.Files)-3).FontSize(10).TextColor(p.Faint)
				}
			})
		}

	})
}

func (a *App) checksumSection(c *ui.Context, t *Task) {
	p := a.palette()
	st := a.checksumState(t.GID)
	labels := make([]string, len(checksumAlgorithms))
	for i, a := range checksumAlgorithms {
		labels[i] = a.Label
	}
	ui.Column(c).Gap(6).Children(func() {
		ui.Row(c).Children(func() {
			ui.Text(c, "文件校验").FontSize(10).TextColor(p.Faint).LetterSpacing(0.4)
			ui.Spacer(c)
			if len(t.Files) > 1 {
				ui.Text(c, "校验第一个文件").FontSize(9.5).TextColor(p.Faint)
			}
		})
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			sel := ui.Select(c, &st.Algo, labels).Width(108).Height(32)
			if sel.Changed() {
				st.Seq++
				st.Computing = false
				st.HasResult = false
				st.Compared = false
				st.Match = false
				st.Err = ""
			}
			in := ui.TextInput(c, &st.Expected).Grow(1).Height(32).FontSize(11).Font("monospace").
				Placeholder("粘贴校验值，如 SHA-256")
			if in.Changed() {
				if st.Computing {
					st.Seq++
					st.Computing = false
				}
				st.HasResult = false
				st.Compared = false
				st.Match = false
				st.Err = ""
			}
			ui.Button(c, "校验").Height(32).OnClick(func() { a.VerifyChecksum(t) })
		})
		switch {
		case st.Computing:
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Spinner(c)
				ui.Text(c, "正在计算…").FontSize(10.5).TextColor(p.Muted)
			})
		case st.Err != "":
			ui.Text(c, st.Err).FontSize(10.5).TextColor(p.Danger)
		case st.HasResult:
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				if st.Compared {
					if st.Match {
						ui.Box(c).Size(7, 7).Radius(999).Background(p.Accent)
						ui.Text(c, "校验通过").FontSize(10.5).Bold().TextColor(p.Accent)
					} else {
						ui.Box(c).Size(7, 7).Radius(999).Background(p.Danger)
						ui.Text(c, "校验不通过").FontSize(10.5).Bold().TextColor(p.Danger)
					}
				} else {
					ui.Text(c, "已计算，填写校验值即可对比").FontSize(10.5).TextColor(p.Muted)
				}
				ui.Spacer(c)
				ui.Button(c, "复制结果").Height(24).OnClick(func() {
					mygo.Clipboard.WriteText(st.Computed)
					a.toastf("已复制校验值")
				})
			})
			ui.Text(c, st.Computed).Font("monospace").FontSize(9.5).TextColor(p.Muted).
				Lines(1, 3).Selectable().Tooltip(st.Computed)
		}
	})
}

func (a *App) detailActions(c *ui.Context, t *Task) {
	p := a.palette()
	ui.Row(c).Gap(8).AlignItems(ui.Center).PaddingY(2).Children(func() {
		label := "暂停"
		switch t.Status {
		case "paused":
			label = "继续"
		case "complete":
			label = "打开文件"
		case "error":
			label = "重试"
		}
		if t.History && t.Status == "error" {
			label = "重试"
		}
		ui.PrimaryButton(c, label).Height(34).PaddingX(16).OnClick(func() {
			a.selectOnly(t)
			switch {
			case t.Status == "complete":
				a.OpenSelected()
			case t.Status == "error":
				a.RetrySelected()
			case t.Status == "paused":
				a.ResumeSelected()
			default:
				a.PauseSelected()
			}
		})
		ui.Button(c, "打开文件夹").Height(34).OnClick(func() {
			a.selectOnly(t)
			a.ShowInFolder()
		})
		ui.Button(c, "复制路径").Height(34).OnClick(func() {
			a.selectOnly(t)
			a.CopyPath()
		})
		ui.Spacer(c)
		ui.Button(c, "移除").Height(34).TextColor(p.Danger).Border(1, p.Danger.Alpha(0.35)).OnClick(func() {
			a.selectOnly(t)
			a.RemoveSelected()
		})
	})
}

func (a *App) selectOnly(t *Task) {
	a.selected = t.GID
	a.sel.Clear()
	a.sel.Add(t.GID)
	a.autoPicked = true
}

func (a *App) statCard(c *ui.Context, label, value string, color ui.Color) ui.Element {
	p := a.palette()
	return ui.Column(c).Grow(1).Padding(8).Gap(2).Radius(10).Background(p.Card).Border(1, p.Border).Children(func() {
		ui.Text(c, label).FontSize(10).TextColor(p.Faint)
		ui.Text(c, value).FontSize(12.5).Bold().TextColor(color).SingleLine().Ellipsis("…")
	})
}

func (a *App) detailMeta(t *Task) string {
	var parts []string
	if t.History {
		parts = append(parts, "历史记录")
	}
	if t.Connections > 0 {
		parts = append(parts, fmt.Sprintf("%d 个连接", t.Connections))
	}
	if proto := protocolOf(t.Sources); proto != "" {
		parts = append(parts, proto)
	}
	if len(parts) == 0 {
		parts = append(parts, "aria2 任务")
	}
	return strings.Join(parts, " · ")
}

func protocolOf(sources []string) string {
	for _, s := range sources {
		if u, err := url.Parse(s); err == nil && u.Scheme != "" {
			return strings.ToUpper(u.Scheme)
		}
	}
	return ""
}

func bigPercent(t *Task) string {
	if t.Total <= 0 {
		return "—"
	}
	return FormatPercent(t.Progress())
}

func detailSize(t *Task) string {
	if t.Total <= 0 {
		return "大小未知"
	}
	return FormatBytes(t.Completed) + " / " + FormatBytes(t.Total)
}

func (a *App) speedChart(c *ui.Context, t *Task) {
	p := a.palette()
	pts := recentSpeeds(a.speedHist[t.GID])
	ui.Box(c).Height(68).FillWidth().Shrink(0).Draw(func(pt *ui.Painter, r ui.Rect) {
		const left = 50
		plot := ui.Rect{X: r.X + left, Y: r.Y + 7, W: r.W - left - 4, H: r.H - 16}
		top := maxInt64(pts)
		if top < 1 {
			top = 1
		}
		for i := 0; i <= 2; i++ {
			y := plot.Y + plot.H*float32(i)/2
			pt.Line(plot.X, y, plot.X+plot.W, y, 1, p.Border)
			v := top - int64(float64(top)*float64(i)/2)
			label := "0"
			if v > 0 {
				label = FormatSpeed(v)
			}
			pt.Text(r.X, y-4.5, label, 9, p.Faint)
		}

		if len(pts) < 2 {
			msg := "正在收集速度数据…"
			if t.Status == "complete" || t.Status == "error" {
				msg = "暂无速度数据"
			}
			pt.Text(plot.X+8, plot.Y+plot.H/2+3, msg, 10.5, p.Faint)
			return
		}
		var line, area ui.Path
		for i, v := range pts {
			x := plot.X + plot.W*float32(i)/float32(len(pts)-1)
			y := plot.Y + plot.H - plot.H*float32(v)/float32(top)
			if i == 0 {
				line.MoveTo(x, y)
				area.MoveTo(x, y)
			} else {
				line.LineTo(x, y)
				area.LineTo(x, y)
			}
		}
		area.LineTo(plot.X+plot.W, plot.Y+plot.H).LineTo(plot.X, plot.Y+plot.H).Close()
		pt.FillPathGradient(&area, ui.LinearGradient{
			From: p.Accent.Alpha(0.26), To: p.Accent.Alpha(0), Angle: 180,
		})
		pt.StrokePath(&line, 2, p.Accent)
		last := pts[len(pts)-1]
		x := plot.X + plot.W
		y := plot.Y + plot.H - plot.H*float32(last)/float32(top)
		pt.Fill(ui.Rect{X: x - 3, Y: y - 3, W: 6, H: 6}, p.Accent, 3)
	})
}

func (a *App) segmentSection(c *ui.Context, t *Task) {
	bits, n, approximate := pieceBits(t)
	if n <= 0 {
		return
	}
	p := a.palette()
	sampled := n > 130
	cols, rows, _ := segmentShape(n, 26, 5)
	if sampled {
		cols, rows = 26, 5
	}
	done := 0
	for _, b := range bits {
		if b {
			done++
		}
	}
	label := fmt.Sprintf("已完成 %d / %d 段", done, n)
	if approximate {
		label = "按进度近似 · " + label
	}
	if sampled {
		label = "采样 · " + label
	}
	cell := float32(10)
	if n <= 32 && cols <= 16 {
		cell = 13
	}
	height := float32(rows)*(cell+3) - 3 + 6
	if height > 80 {
		height = 80
	}
	if height < 22 {
		height = 22
	}
	ui.Column(c).Gap(5).Children(func() {
		ui.Row(c).Children(func() {
			ui.Text(c, "分段分布").FontSize(10).TextColor(p.Faint).LetterSpacing(0.4)
			ui.Spacer(c)
			ui.Text(c, label).FontSize(10).TextColor(p.Faint)
		})
		a.segmentMap(c, t, bits, n, sampled, cols, rows, cell, height)
	})
}

func (a *App) segmentMap(c *ui.Context, t *Task, bits []bool, n int, sampled bool, cols, rows int, cell, height float32) {
	p := a.palette()
	doneColor := p.Accent
	if t.Status == "error" {
		doneColor = p.Danger
	}
	ui.Box(c).Height(height).FillWidth().Shrink(0).MinHeight(height).Draw(func(pt *ui.Painter, r ui.Rect) {
		const gap = float32(3)
		if w := float32(cols)*(cell+gap) - gap; w > r.W {
			cell = (r.W - float32(cols-1)*gap) / float32(cols)
			if cell < 6 {
				cell = 6
			}
		}
		if h := float32(rows)*(cell+gap) - gap; h > r.H {
			cell = (r.H - float32(rows-1)*gap) / float32(rows)
			if cell < 5 {
				cell = 5
			}
		}
		step := cell + gap
		gridW := float32(cols)*step - gap
		gridH := float32(rows)*step - gap
		x0 := r.X + (r.W-gridW)/2
		y0 := r.Y + (r.H-gridH)/2
		total := n
		if sampled {
			total = cols * rows
		}
		for i := 0; i < total; i++ {
			filled := false
			if sampled {
				idx := i * len(bits) / total
				if idx < len(bits) {
					filled = bits[idx]
				}
			} else if i < len(bits) {
				filled = bits[i]
			}
			col, row := i%cols, i/cols
			color := p.Track
			if filled {
				color = doneColor
			}
			pt.Fill(ui.Rect{
				X: x0 + float32(col)*step,
				Y: y0 + float32(row)*step,
				W: cell, H: cell,
			}, color, 2.5)
		}
	})
}

// pieceBits returns the piece states of a task, trimmed to its real piece
// count, with the count and whether the states are only an approximation.
func pieceBits(t *Task) (bits []bool, n int, approximate bool) {
	raw := parseBitfield(t.Bitfield)
	bits = raw
	n = t.NumPieces
	if n <= 0 {
		n = len(bits)
	}
	if n <= 0 {
		return nil, 0, false
	}
	if len(bits) > n {
		bits = bits[:n]
	}
	if len(bits) < n {
		if t.Status != "complete" {
			approximate = true
		}
		pad := t.Status == "complete"
		for len(bits) < n {
			bits = append(bits, pad)
		}
	}
	if len(bits) == 0 {
		bits = make([]bool, n)
	}
	if t.Status == "complete" {
		for i := range bits {
			bits[i] = true
		}
	} else if len(raw) == 0 {
		approximate = true
		done := int(t.Progress() * float64(n))
		for i := 0; i < done && i < n; i++ {
			bits[i] = true
		}
	}
	return bits, n, approximate
}

func segmentShape(n, maxCols, maxRows int) (cols, rows int, exact bool) {
	best := 0
	for c := 1; c <= maxCols; c++ {
		if n%c != 0 {
			continue
		}
		r := n / c
		if r > maxRows {
			continue
		}
		if best == 0 || absInt(c-16) < absInt(best-16) {
			best = c
		}
	}
	if best > 0 {
		return best, n / best, true
	}
	cols = n
	if cols > maxCols {
		cols = maxCols
	}
	rows = (n + cols - 1) / cols
	return cols, rows, false
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func parseBitfield(s string) []bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	bits := make([]bool, 0, len(s)*4)
	for _, ch := range s {
		var v byte
		switch {
		case ch >= '0' && ch <= '9':
			v = byte(ch - '0')
		case ch >= 'a' && ch <= 'f':
			v = byte(ch-'a') + 10
		case ch >= 'A' && ch <= 'F':
			v = byte(ch-'A') + 10
		default:
			return nil
		}
		for b := 3; b >= 0; b-- {
			bits = append(bits, v&(1<<uint(b)) != 0)
		}
	}
	return bits
}

func statusFileLength(s string) int64 {
	n, _ := ParseSize(s)
	// FormatBytes only needs an approximation; ParseSize treats plain
	// numbers as bytes and suffixes as binary units.
	return n
}

func recentSpeeds(v []int64) []int64 {
	if len(v) > 34 {
		v = v[len(v)-34:]
	}
	return append([]int64(nil), v...)
}

func maxInt64(v []int64) int64 {
	var top int64
	for _, n := range v {
		if n > top {
			top = n
		}
	}
	return top
}
