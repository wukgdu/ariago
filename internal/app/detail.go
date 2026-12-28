package app

import (
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/wukgdu/ariago/internal/aria2"
)

func (a *App) detailPane() {
	p := a.palette()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(p.Panel), s.Padding(18, 20), s.Gap(10)).Children(func() {
		ui.Text("任务详情").Style(s.FontSize(10.5), s.TextColor(p.Faint))
		ui.DynamicOn(func() string { return a.selected.Get() }, func(gid string) {
			a.detailFor(gid)
		})
	})
}

func (a *App) detailFor(gid string) {
	ui.Show(func() bool {
		a.rev.Get()
		return a.byGID[gid] == nil
	}, func() {
		p := a.palette()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(10)).Children(func() {
			ui.Row().Style(s.Width(56), s.Height(56), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(p.AccentSoft)).Children(func() {
				icon(iconFile, 24, p.Accent)
			})
			ui.Text("选择一个任务").Style(s.FontSize(14), s.FontWeight(s.Bold), s.TextColor(p.Text))
			ui.Text("进度、速度、分片和文件信息会显示在这里").Style(s.FontSize(11.5), s.TextColor(p.Muted))
		})
	}, func() {
		p := a.palette()
		ui.Row().Style(s.Align(s.Center)).Children(func() {
			ui.Spacer()
			ui.Text("GID "+shorten(gid, 10)).Style(s.FontSize(10), s.TextColor(p.Faint)).Tooltip("点击复制 GID").OnClick(func() {
				mygo.Clipboard.WriteText(gid)
				a.toastf("已复制 GID")
			})
		})

		ui.ScrollView().Style(s.Grow(1)).Children(func() {
			a.detailContent(gid)
		})
		ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(p.Border))
		a.detailActions(gid)
	})
}

func (a *App) taskValue(gid string) *Task {
	a.rev.Get()
	return a.byGID[gid]
}

func (a *App) detailContent(gid string) {
	p := a.palette()
	t := a.byGID[gid]
	name := gid
	if t != nil {
		name = t.Name
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
		ui.Row().Style(s.Gap(12), s.Align(s.Center)).Children(func() {
			a.iconTile(&Task{Name: name}, 44)
			ui.Column().Style(s.Grow(1), s.Gap(4)).Children(func() {
				ui.Text(a.taskText(gid, func(t *Task) string { return t.Name })).
					Style(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(p.Text), s.Ellipsis("…"), s.MaxLines(2))
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					a.statusPill(func() *Task { return a.taskValue(gid) })
					ui.Text(a.taskText(gid, a.detailMeta)).Style(s.FontSize(11), s.TextColor(p.Muted), s.SingleLine(true), s.Ellipsis("…"))
				})
			})
		})

		ui.Column().Style(s.Gap(6)).Children(func() {
			ui.Row().Style(s.Align(s.End)).Children(func() {
				ui.Text(a.taskText(gid, bigPercent)).Style(s.FontSize(30), s.FontWeight(s.Bold), s.TextColor(p.Text))
				ui.Spacer()
				ui.Text(a.taskText(gid, detailSize)).Style(s.FontSize(12), s.TextColor(p.Muted))
			})
			ui.ProgressBar(func() float64 {
				t := a.taskValue(gid)
				if t == nil {
					return 0
				}
				return t.Progress()
			}).Style(s.Height(8),
				s.TextColor(func() s.Color {
					t := a.taskValue(gid)
					if t == nil {
						return p.Accent
					}
					return percentColor(p, t.Status)
				}),
				s.Background(p.Track))
		})

		ui.Show(func() bool {
			t := a.taskValue(gid)
			return t != nil && t.Status == "complete"
		}, func() {
			ui.Row().Style(s.Gap(10)).Children(func() {
				a.statCard("平均速度", a.taskText(gid, func(t *Task) string { return speedOrDash(t.AverageSpeed()) }), p.Accent)
				a.statCard("完成时间", a.taskText(gid, func(t *Task) string { return t.FinishedTime() }), p.Text)
			})
			a.checksumSection(gid)
		})

		ui.Show(func() bool {
			t := a.taskValue(gid)
			return t != nil && t.Status == "error"
		}, func() {
			ui.Column().Style(s.Padding(10, 12), s.Radius(8), s.Background(p.DangerSoft)).Children(func() {
				ui.Text(a.taskText(gid, func(t *Task) string { return t.ErrorDetail() })).
					Style(s.FontSize(11.5), s.TextColor(p.Danger), s.MaxLines(4)).
					Selectable()
			})
		})

		ui.Show(func() bool {
			t := a.taskValue(gid)
			return t != nil && t.Status != "complete" && t.Status != "error"
		}, func() {
			ui.Row().Style(s.Gap(10)).Children(func() {
				a.statCard("速度", a.taskText(gid, func(t *Task) string { return speedOrDash(t.DownSpeed) }), p.Accent)
				a.statCard("剩余", a.taskText(gid, func(t *Task) string { return t.ETA() }), p.Text)
				a.statCard("当前连接", a.taskText(gid, func(t *Task) string { return fmt.Sprint(t.Connections) }), p.Text).
					Tooltip("当前活动连接数，不是上限；aria2 会复用连接，数量可能下降")
			})
		})

		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			icon(iconFolder, 13, p.Faint)
			ui.Text("保存至").Style(s.FontSize(10.5), s.TextColor(p.Faint))
			ui.Text(a.taskText(gid, func(t *Task) string { return ShortPath(t.Dir) })).
				Style(s.FontSize(11), s.TextColor(p.Text), s.Grow(1), s.TextAlign(s.End), s.SingleLine(true), s.Ellipsis("…")).
				Tooltip(a.taskText(gid, func(t *Task) string { return t.Dir }))
		})

		ui.Show(func() bool {
			t := a.taskValue(gid)
			return t != nil && (len(a.speedHist[t.GID]) > 1 || t.Status == "active")
		}, func() {
			ui.Column().Style(s.Gap(4)).Children(func() {
				ui.Dynamic(func() {
					a.rev.Get()
					p := a.palette()
					ui.Row().Children(func() {
						ui.Text("最近 30 秒速度").Style(s.FontSize(10), s.TextColor(p.Faint), s.LetterSpacing(0.4))
						ui.Spacer()
						t := a.byGID[gid]
						if t == nil {
							return
						}
						if pts := recentSpeeds(a.speedHist[t.GID]); len(pts) > 0 {
							ui.Textf("峰值 %s", FormatSpeed(maxInt64(pts))).Style(s.FontSize(10), s.TextColor(p.Faint))
						}
					})
					if t := a.byGID[gid]; t != nil {
						a.speedChart(t)
					}
				})
			})
		})

		ui.Dynamic(func() {
			a.rev.Get()
			if t := a.byGID[gid]; t != nil {
				a.segmentSection(t)
			}
		})

		ui.Show(func() bool {
			t := a.taskValue(gid)
			return t != nil && len(t.Files) > 0
		}, func() {
			p := a.palette()
			ui.Column().Style(s.Gap(2)).Children(func() {
				ui.Text("文件").Style(s.FontSize(10), s.TextColor(p.Faint), s.LetterSpacing(0.4))
				ui.For(func() []aria2.File {
					t := a.taskValue(gid)
					if t == nil {
						return nil
					}
					shown := t.Files
					if len(shown) > 3 {
						shown = shown[:3]
					}
					return shown
				}, func(f aria2.File) string { return f.Path + "|" + f.Length }, func(f aria2.File) {
					name := filepath.Base(f.Path)
					if name == "." || name == "" {
						name = ""
					}
					ui.Row().Style(s.Height(28), s.Gap(8), s.Align(s.Center)).Children(func() {
						icon(iconFile, 13, p.Faint)
						ui.Text(func() string {
							if name != "" {
								return name
							}
							t := a.taskValue(gid)
							if t == nil {
								return ""
							}
							return t.Name
						}).Style(s.FontSize(11), s.TextColor(p.Text), s.Grow(1), s.SingleLine(true), s.Ellipsis("…"))
						ui.Text(FormatBytes(statusFileLength(f.Length))).Style(s.FontSize(10), s.TextColor(p.Faint))
					})
				})
				ui.Show(func() bool {
					t := a.taskValue(gid)
					return t != nil && len(t.Files) > 3
				}, func() {
					ui.Text(a.taskText(gid, func(t *Task) string {
						return fmt.Sprintf("还有 %d 个文件", len(t.Files)-3)
					})).Style(s.FontSize(10), s.TextColor(p.Faint))
				})
			})
		})

	})
}

func (a *App) checksumSection(gid string) {
	p := a.palette()
	st := a.checksumState(gid)
	labels := make([]string, len(checksumAlgorithms))
	for i, a := range checksumAlgorithms {
		labels[i] = a.Label
	}
	ui.Column().Style(s.Gap(6)).Children(func() {
		ui.Row().Children(func() {
			ui.Text("文件校验").Style(s.FontSize(10), s.TextColor(p.Faint), s.LetterSpacing(0.4))
			ui.Spacer()
			ui.Show(func() bool {
				t := a.taskValue(gid)
				return t != nil && len(t.Files) > 1
			}, func() {
				ui.Text("校验第一个文件").Style(s.FontSize(9.5), s.TextColor(p.Faint))
			})
		})
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			ui.Select(st.AlgoSig, labels).Style(s.Width(108), s.Height(32)).OnChange(func() {
				st.Algo = st.AlgoSig.Peek()
				st.Seq++
				st.Computing = false
				st.HasResult = false
				st.Compared = false
				st.Match = false
				st.Err = ""
				a.bumpChecksums()
			})
			ui.TextInput(st.ExpectedSig).
				Placeholder("粘贴校验值，如 SHA-256").
				Style(s.Grow(1), s.Height(32), s.FontSize(11), s.Font("monospace")).
				OnChange(func() {
					st.Expected = st.ExpectedSig.Peek()
					if st.Computing {
						st.Seq++
						st.Computing = false
					}
					st.HasResult = false
					st.Compared = false
					st.Match = false
					st.Err = ""
					a.bumpChecksums()
				})
			ui.Button("校验").Style(s.Height(32)).OnClick(func() {
				if t := a.byGID[gid]; t != nil {
					a.VerifyChecksum(t)
				}
			})
		})
		ui.Dynamic(func() {
			a.checksumRev.Get()
			switch {
			case st.Computing:
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					ui.Spinner()
					ui.Text("正在计算…").Style(s.FontSize(10.5), s.TextColor(p.Muted))
				})
			case st.Err != "":
				ui.Text(st.Err).Style(s.FontSize(10.5), s.TextColor(p.Danger))
			case st.HasResult:
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					if st.Compared {
						if st.Match {
							ui.Box().Style(s.Width(7), s.Height(7), s.Radius(999), s.Background(p.Accent))
							ui.Text("校验通过").Style(s.FontSize(10.5), s.FontWeight(s.Bold), s.TextColor(p.Accent))
						} else {
							ui.Box().Style(s.Width(7), s.Height(7), s.Radius(999), s.Background(p.Danger))
							ui.Text("校验不通过").Style(s.FontSize(10.5), s.FontWeight(s.Bold), s.TextColor(p.Danger))
						}
					} else {
						ui.Text("已计算，填写校验值即可对比").Style(s.FontSize(10.5), s.TextColor(p.Muted))
					}
					ui.Spacer()
					ui.Button("复制结果").Style(s.Height(24)).OnClick(func() {
						mygo.Clipboard.WriteText(st.Computed)
						a.toastf("已复制校验值")
					})
				})
				ui.Text(func() string {
					a.checksumRev.Get()
					return st.Computed
				}).Style(s.Font("monospace"), s.FontSize(9.5), s.TextColor(p.Muted), s.MaxLines(3)).
					Selectable().Tooltip(func() string {
					a.checksumRev.Get()
					return st.Computed
				})
			}
		})
	})
}

func (a *App) detailActions(gid string) {
	p := a.palette()
	ui.Row().Style(s.Gap(8), s.Align(s.Center), s.Padding(2, 0, 2, 0)).Children(func() {
		ui.PrimaryButton(func() string {
			a.rev.Get()
			t := a.byGID[gid]
			if t == nil {
				return "暂停"
			}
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
			return label
		}).Style(s.Height(34), s.Padding(0, 16, 0, 16)).OnClick(func() {
			t := a.byGID[gid]
			if t == nil {
				return
			}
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
		ui.Button("打开文件夹").Style(s.Height(34)).OnClick(func() {
			a.selectGID(gid)
			a.ShowInFolder()
		})
		ui.Button("复制路径").Style(s.Height(34)).OnClick(func() {
			a.selectGID(gid)
			a.CopyPath()
		})
		ui.Spacer()
		ui.Button("移除").Style(s.Height(34), s.TextColor(p.Danger), s.BorderWidth(1), s.BorderColor(p.Danger.Alpha(0.35))).OnClick(func() {
			a.selectGID(gid)
			a.RemoveSelected()
		})
	})
}

func (a *App) selectOnly(t *Task) {
	a.selected.Set(t.GID)
	a.sel.Clear()
	a.sel.Add(t.GID)
	a.autoPicked = true
}

func (a *App) selectGID(gid string) {
	a.selected.Set(gid)
	a.sel.Clear()
	a.sel.Add(gid)
	a.autoPicked = true
}

func (a *App) statCard(label string, value func() string, color s.Color) ui.Element {
	p := a.palette()
	return ui.Column().Style(s.Grow(1), s.Padding(8), s.Gap(2), s.Radius(10), s.Background(p.Card), s.BorderWidth(1), s.BorderColor(p.Border)).Children(func() {
		ui.Text(label).Style(s.FontSize(10), s.TextColor(p.Faint))
		ui.Text(value).Style(s.FontSize(12.5), s.FontWeight(s.Bold), s.TextColor(color), s.SingleLine(true), s.Ellipsis("…"))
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

func (a *App) speedChart(t *Task) {
	p := a.palette()
	pts := recentSpeeds(a.speedHist[t.GID])
	ui.Box().Style(s.Height(68), s.Width(s.Fill), s.NoShrink(true)).Draw(func(pt *ui.Painter, r ui.Rect) {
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
			pt.Text(pt.ShapeText(label, s.Of(s.FontSize(9)), 200), r.X, y-4.5, p.Faint)
		}

		if len(pts) < 2 {
			msg := "正在收集速度数据…"
			if t.Status == "complete" || t.Status == "error" {
				msg = "暂无速度数据"
			}
			pt.Text(pt.ShapeText(msg, s.Of(s.FontSize(10.5)), plot.W), plot.X+8, plot.Y+plot.H/2+3, p.Faint)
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

func (a *App) segmentSection(t *Task) {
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
	ui.Column().Style(s.Gap(5)).Children(func() {
		ui.Row().Children(func() {
			ui.Text("分段分布").Style(s.FontSize(10), s.TextColor(p.Faint), s.LetterSpacing(0.4))
			ui.Spacer()
			ui.Text(label).Style(s.FontSize(10), s.TextColor(p.Faint))
		})
		a.segmentMap(t, bits, n, sampled, cols, rows, cell, height)
	})
}

func (a *App) segmentMap(t *Task, bits []bool, n int, sampled bool, cols, rows int, cell, height float32) {
	p := a.palette()
	doneColor := p.Accent
	if t.Status == "error" {
		doneColor = p.Danger
	}
	ui.Box().Style(s.Height(height), s.Width(s.Fill), s.NoShrink(true), s.MinHeight(height)).Draw(func(pt *ui.Painter, r ui.Rect) {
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
