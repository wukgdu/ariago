package app

import (
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	fileAllocLabels = []string{"不预分配", "预分配", "截断", "快速分配"}
	fileAllocValues = []string{"none", "prealloc", "trunc", "falloc"}
	modeLabels      = []string{"自动（推荐）", "始终由 AriaGo 启动", "仅连接已有 aria2"}
	modeValues      = []string{ModeAuto, ModeManaged, ModeAttach}
	themeLabels     = []string{"跟随系统", "浅色", "深色"}
	themeValues     = []string{ThemeSystem, ThemeLight, ThemeDark}
)

func (a *App) addDialog() {
	ui.Dialog(a.addOpen, func(panel ui.Element) {
		p := a.palette()
		editing := a.editGID != ""
		title, submit := "新建下载", "开始下载"
		if editing {
			title, submit = "修改下载设置", "保存并续传"
		}
		panel.Style(s.Width(660), s.MaxWidth(660), s.Padding(22), s.Gap(12), s.Background(p.Card), s.Radius(14), s.BorderWidth(1), s.BorderColor(p.Border), s.Shadow(s.BoxShadow{X: 0, Y: 12, Blur: 30, Spread: 0, Color: p.Shadow})).
			Children(func() {
				ui.Row().Style(s.Align(s.Center)).Children(func() {
					ui.Text(title).Style(s.FontSize(17), s.FontWeight(s.Bold), s.TextColor(p.Text))
					ui.Spacer()
					ui.Button("✕").Style(s.Width(30), s.Height(28), s.Padding(0), s.Background(s.Transparent), s.BorderWidth(0), s.BorderColor(s.Transparent), s.TextColor(p.Muted)).OnClick(a.CloseAdd)
				})

				ui.ScrollView().Style(s.MaxHeight(500), s.NoShrink(true)).Scrollbars(false).Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
						ui.Text("下载链接").Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(p.Text))
						ui.Text("每行一个").Style(s.FontSize(10.5), s.TextColor(p.Faint))
						ui.Spacer()
						if !editing {
							ui.Button("粘贴").Style(s.Height(26)).OnClick(a.PasteClipboard)
							ui.Button("导入 Metalink…").Style(s.Height(26)).OnClick(a.ImportMetalink)
						}
					})
					links := ui.TextArea(a.addS.URLs).
						Placeholder("https://example.com/file.zip\nhttps://example.com/another.iso").
						Lines(1, 5).
						Style(s.Height(108), s.FontSize(12.5), s.BorderWidth(1), s.BorderColor(p.Border), s.Radius(10)).
						AutoFocus().
						OnChange(func() { a.add.URLs = a.addS.URLs.Peek() })
					if editing {
						links.ReadOnly(true)
					}
					if editing {
						ui.Text("保存后会停止当前任务，并用原文件继续下载；链接不可修改。").
							Style(s.FontSize(10.5), s.TextColor(p.Faint))
					} else {
						ui.Text("支持 HTTP / HTTPS / FTP / SFTP。当前版本不支持 BT、Magnet 和 .torrent。").
							Style(s.FontSize(10.5), s.TextColor(p.Faint))
					}

					ui.Field("保存到", func() {
						ui.Row().Style(s.Gap(8)).Children(func() {
							ui.TextInput(a.addS.Dir).
								Style(s.Grow(1), s.Height(34), s.FontSize(12)).
								ReadOnly(editing).
								OnChange(func() { a.add.Dir = a.addS.Dir.Peek() })
							if !editing {
								if dirs := a.addDirChoices(); len(dirs) > 1 {
									ui.PopoverMenuButton("最近", func(m *ui.Menu) {
										for _, d := range dirs {
											dir := d
											m.Item(ShortPath(dir)).OnClick(func() {
												a.add.Dir = dir
												a.addS.Dir.Set(dir)
											})
										}
									}).Style(s.Height(34))
								}
								ui.Button("选择…").Style(s.Height(34)).OnClick(a.ChooseAddDir)
							}
						})
					})

					ui.Row().Style(s.Gap(12)).Children(func() {
						ui.Field("文件名（可选）", func() {
							ui.TextInput(a.addS.Out).
								Placeholder("留空则按服务器返回的文件名").
								Style(s.Grow(1), s.Height(34), s.FontSize(12)).
								ReadOnly(editing).
								OnChange(func() { a.add.Out = a.addS.Out.Peek() })

						}).Style(s.Grow(1))
						ui.Field("连接数", func() {
							ui.NumberInput(a.addS.Split, 1, 64, 1).
								Style(s.Width(90), s.Height(34)).
								OnChange(func() { a.add.Split = int(a.addS.Split.Peek()) })
						})
						ui.Field("每服务器连接数", func() {
							ui.NumberInput(a.addS.MaxConn, 1, 16, 1).
								Style(s.Width(100), s.Height(34)).
								OnChange(func() { a.add.MaxConn = int(a.addS.MaxConn.Peek()) })
						})
						ui.Field("限速（可选）", func() {
							ui.TextInput(a.addS.Speed).
								Placeholder("如 5M").
								Style(s.Width(110), s.Height(34), s.FontSize(12)).
								OnChange(func() { a.add.Speed = a.addS.Speed.Peek() })
						})
					})

					ui.Field("分段大小", func() {
						ui.Column().Style(s.Gap(4)).Children(func() {
							a.minSplitField(a.addS.MinSplit, func(v string) { a.add.MinSplit = v })
							ui.Text("越小越能把剩余部分再切开，连接更持久；范围 1M–1024M。").
								Style(s.FontSize(10.5), s.TextColor(p.Faint))
						})
					})

					ui.Row().Style(s.Gap(18)).Children(func() {
						if !editing {
							ui.Checkbox(a.addS.Mirror, "多行合并为同一任务的镜像").
								OnChange(func() { a.add.Mirror = a.addS.Mirror.Peek() })
						}
						ui.Checkbox(a.addS.StartPaused, "添加后暂停").
							OnChange(func() { a.add.StartPaused = a.addS.StartPaused.Peek() })
					})

					ui.Collapsible("高级选项", a.addS.Advanced, func() {
						ui.Field("Referer", func() {
							ui.TextInput(a.addS.Referer).
								Style(s.Grow(1), s.Height(32), s.FontSize(12)).
								OnChange(func() { a.add.Referer = a.addS.Referer.Peek() })
						})
						ui.Field("Cookie", func() {
							ui.TextInput(a.addS.Cookie).
								Style(s.Grow(1), s.Height(32), s.FontSize(12)).
								OnChange(func() { a.add.Cookie = a.addS.Cookie.Peek() })
						})
						ui.Field("User-Agent", func() {
							ui.TextInput(a.addS.UserAgent).
								Style(s.Grow(1), s.Height(32), s.FontSize(12)).
								OnChange(func() { a.add.UserAgent = a.addS.UserAgent.Peek() })
						})
						ui.Row().Style(s.Gap(12)).Children(func() {
							ui.Field("HTTP 用户名", func() {
								ui.TextInput(a.addS.User).
									Style(s.Grow(1), s.Height(32), s.FontSize(12)).
									OnChange(func() { a.add.User = a.addS.User.Peek() })
							}).Style(s.Grow(1))
							ui.Field("HTTP 密码", func() {
								ui.TextInput(a.addS.Pass).Password(true).
									Style(s.Grow(1), s.Height(32), s.FontSize(12)).
									OnChange(func() { a.add.Pass = a.addS.Pass.Peek() })
							}).Style(s.Grow(1))
						})
						ui.Row().Style(s.Gap(12)).Children(func() {
							ui.Field("FTP 用户名", func() {
								ui.TextInput(a.addS.FTPUser).
									Style(s.Grow(1), s.Height(32), s.FontSize(12)).
									OnChange(func() { a.add.FTPUser = a.addS.FTPUser.Peek() })
							}).Style(s.Grow(1))
							ui.Field("FTP 密码", func() {
								ui.TextInput(a.addS.FTPPass).Password(true).
									Style(s.Grow(1), s.Height(32), s.FontSize(12)).
									OnChange(func() { a.add.FTPPass = a.addS.FTPPass.Peek() })
							}).Style(s.Grow(1))
						})
						ui.Field("代理", func() {
							ui.TextInput(a.addS.Proxy).
								Placeholder("如 http://127.0.0.1:7890").
								Style(s.Grow(1), s.Height(32), s.FontSize(12)).
								OnChange(func() { a.add.Proxy = a.addS.Proxy.Peek() })

						})
						ui.Row().Style(s.Gap(12)).Children(func() {
							ui.Field("代理用户名", func() {
								ui.TextInput(a.addS.ProxyUser).
									Style(s.Grow(1), s.Height(32), s.FontSize(12)).
									OnChange(func() { a.add.ProxyUser = a.addS.ProxyUser.Peek() })
							}).Style(s.Grow(1))
							ui.Field("代理密码", func() {
								ui.TextInput(a.addS.ProxyPass).Password(true).
									Style(s.Grow(1), s.Height(32), s.FontSize(12)).
									OnChange(func() { a.add.ProxyPass = a.addS.ProxyPass.Peek() })
							}).Style(s.Grow(1))
						})
					})

					ui.Show(func() bool { return a.addErr.Get() != "" }, func() {
						ui.Text(a.addErr).Style(s.FontSize(11.5), s.TextColor(p.Danger))
					})
				})

				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Spacer()
					ui.Button("取消").Style(s.Height(34)).OnClick(a.CloseAdd)
					ui.PrimaryButton(submit).Style(s.Height(34), s.Padding(0, 18, 0, 18)).OnClick(a.SubmitAdd)
				})
			})
	})
}

func (a *App) confirmDialog() {
	ui.Dialog(a.confirmOpen, func(panel ui.Element) {
		p := a.palette()
		panel.Style(s.Width(430), s.Padding(22), s.Gap(12), s.Background(p.Card), s.Radius(14), s.BorderWidth(1), s.BorderColor(p.Border), s.Shadow(s.BoxShadow{X: 0, Y: 12, Blur: 30, Spread: 0, Color: p.Shadow})).
			Children(func() {
				ui.Text(a.confirmTitle).Style(s.FontSize(16), s.FontWeight(s.Bold), s.TextColor(p.Text))
				ui.Text(a.confirmBody).Style(s.FontSize(12), s.TextColor(p.Muted), s.MaxLines(4))
				if a.confirmShowFiles {
					ui.Checkbox(a.confirmRemoveFiles, "同时删除已下载的文件和 .aria2 控制文件")
				}
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Spacer()
					ui.Button("取消").Style(s.Height(34)).OnClick(a.CloseConfirm)
					if a.confirmDanger {
						ui.Button("确定").Style(s.Height(34), s.TextColor(p.Danger), s.BorderWidth(1), s.BorderColor(p.Danger.Alpha(0.4))).OnClick(a.ConfirmAction)
					} else {
						ui.PrimaryButton("确定").Style(s.Height(34)).OnClick(a.ConfirmAction)
					}
				})
			})
	})
}

// OpenSettingsTab opens settings at one section.
func (a *App) OpenSettingsTab(tab string) {
	a.OpenSettings()
	a.settingsTab.Set(tab)
}

func (a *App) settingsDialog() {
	ui.Dialog(a.settingsOpen, func(panel ui.Element) {
		p := a.palette()
		panel.Style(s.Width(860), s.MaxWidth(860), s.Height(640), s.Background(p.Card), s.Radius(14), s.BorderWidth(1), s.BorderColor(p.Border), s.Shadow(s.BoxShadow{X: 0, Y: 16, Blur: 36, Spread: 0, Color: p.Shadow})).
			Children(func() {
				ui.Row().Style(s.Height(56), s.Padding(0, 20, 0, 20), s.Align(s.Center)).Children(func() {
					ui.Text("设置").Style(s.FontSize(17), s.FontWeight(s.Bold), s.TextColor(p.Text))
					ui.Spacer()
					ui.Button("✕").Style(s.Width(30), s.Height(28), s.Padding(0), s.Background(s.Transparent), s.BorderWidth(0), s.BorderColor(s.Transparent), s.TextColor(p.Muted)).OnClick(a.CloseSettings)
				})
				ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(p.Border))

				ui.Row().Style(s.Grow(1)).Children(func() {
					ui.Sidebar(a.settingsTab, func() {
						ui.SidebarItem("general", nil, "通用")
						ui.SidebarItem("connection", nil, "连接")
						ui.SidebarItem("speed", nil, "速度")
						ui.SidebarItem("network", nil, "网络")
						ui.SidebarItem("appearance", nil, "外观")
						ui.SidebarItem("advanced", nil, "高级")
						ui.SidebarItem("about", nil, "关于")
					}).Style(s.Width(170), s.Height(s.Fill))
					ui.Box().Style(s.Width(1), s.Height(s.Fill), s.Background(p.Border))
					ui.ScrollView().Style(s.Grow(1), s.Height(s.Fill), s.Justify(s.Start), s.Padding(20, 24), s.Gap(14)).Scrollbars(true).Children(func() {
						ui.DynamicOn(func() string { return a.settingsTab.Get() }, func(tab string) {
							switch tab {
							case "connection":
								a.settingsConnection()
							case "speed":
								a.settingsSpeed()
							case "network":
								a.settingsNetwork()
							case "appearance":
								a.settingsAppearance()
							case "advanced":
								a.settingsAdvanced()
							case "about":
								a.settingsAbout()
							default:
								a.settingsGeneral()
							}
						})
					})
				})

				ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(p.Border))
				ui.Row().Style(s.Height(58), s.Padding(0, 20, 0, 20), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Show(func() bool { return a.settingsMsg.Get() != "" }, func() {
						ui.Text(a.settingsMsg).Style(s.FontSize(11),
							s.TextColor(func() s.Color {
								if a.settingsErr.Get() {
									return p.Danger
								}
								return p.Accent
							}),
							s.SingleLine(true), s.Ellipsis("…"), s.Grow(1))
					}, func() {
						ui.Spacer()
					})
					ui.Show(func() bool { return a.settingsBusy.Get() }, func() {
						ui.Button("取消").Style(s.Height(34)).Disabled(true)
						ui.PrimaryButton("应用中…").Style(s.Height(34), s.Padding(0, 18, 0, 18)).Disabled(true)
					}, func() {
						ui.Button("取消").Style(s.Height(34)).OnClick(a.CloseSettings)
						ui.PrimaryButton("保存").Style(s.Height(34), s.Padding(0, 18, 0, 18)).OnClick(a.SaveSettings)
					})
				})
			})
	})
}

func (a *App) settingsHeading(title, desc string) {
	p := a.palette()
	ui.Text(title).Style(s.FontSize(16), s.FontWeight(s.Bold), s.TextColor(p.Text))
	ui.Text(desc).Style(s.FontSize(11.5), s.TextColor(p.Muted))
}

func (a *App) settingsGeneral() {
	p := a.palette()
	a.settingsHeading("通用", "下载位置、文件分配和日常行为。")

	ui.Field("下载目录", func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.TextInput(a.settingsS.DownloadDir).
				Style(s.Grow(1), s.Height(34), s.FontSize(12)).
				OnChange(func() { a.settings.DownloadDir = a.settingsS.DownloadDir.Peek() })
			ui.Button("选择…").Style(s.Height(34)).OnClick(a.ChooseSettingsDir)
		})
	})

	ui.Field("文件预分配", func() {
		ui.Select(a.settingsS.FileAlloc, fileAllocLabels).
			Style(s.Width(180), s.Height(32)).
			OnChange(func() {
				a.settings.FileAlloc = pickValue(fileAllocValues, indexOf(fileAllocLabels, a.settingsS.FileAlloc.Peek()), a.settings.FileAlloc)
			})
	})
	ui.Text("不预分配不会预先占用磁盘空间；但多连接下载时 aria2 仍会创建一个逻辑大小等于文件大小的稀疏文件，用 du 查看实际占用。").
		Style(s.FontSize(10.5), s.TextColor(p.Faint), s.MaxLines(3))

	ui.Row().Style(s.Gap(16)).Children(func() {
		ui.Field("失败重试次数", func() {
			ui.NumberInput(a.settingsS.MaxTries, 0, 20, 1).
				Style(s.Width(100), s.Height(32)).
				OnChange(func() { a.settings.MaxTries = int(a.settingsS.MaxTries.Peek()) })
		})
		ui.Field("超时（秒）", func() {
			ui.NumberInput(a.settingsS.Timeout, 5, 600, 5).
				Style(s.Width(100), s.Height(32)).
				OnChange(func() { a.settings.Timeout = int(a.settingsS.Timeout.Peek()) })
		})
	})

	ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(p.Border))
	ui.Text("行为").Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(p.Text))
	ui.Row().Style(s.Gap(24), s.Align(s.Start)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(8)).Children(func() {
			a.switchRow("添加后暂停", "新任务加入队列但不立即开始。", a.settingsS.StartPaused, func(v bool) { a.settings.StartPaused = v })
			a.switchRow("完成后通知", "下载完成时显示系统通知。", a.settingsS.NotifyComplete, func(v bool) { a.settings.NotifyComplete = v })
			a.switchRow("失败时通知", "任务出错时显示系统通知。", a.settingsS.NotifyError, func(v bool) { a.settings.NotifyError = v })
		})
		ui.Column().Style(s.Grow(1), s.Gap(8)).Children(func() {
			a.switchRow("关闭到托盘", "关闭窗口时隐藏到托盘，而不是退出。", a.settingsS.CloseToTray, func(v bool) { a.settings.CloseToTray = v })
			a.switchRow("开机自启", "登录桌面后自动启动 AriaGo。", a.settingsS.AutoStart, func(v bool) { a.settings.AutoStart = v })
		})
	})
}

func (a *App) settingsConnection() {
	p := a.palette()
	a.settingsHeading("连接", "AriaGo 默认优先连接本机已有的 aria2；没有时自动启动一个受管理的 aria2c。")

	ui.Field("启动方式", func() {
		ui.Select(a.settingsS.Mode, modeLabels).
			Style(s.Width(240), s.Height(32)).
			OnChange(func() {
				a.settings.Mode = pickValue(modeValues, indexOf(modeLabels, a.settingsS.Mode.Peek()), a.settings.Mode)
			})
	})

	ui.Row().Style(s.Gap(16)).Children(func() {
		ui.Field("RPC 端口", func() {
			ui.NumberInput(a.settingsS.Port, 1024, 65535, 1).
				Style(s.Width(110), s.Height(32)).
				OnChange(func() { a.settings.Port = int(a.settingsS.Port.Peek()) })
		})
		ui.Field("aria2c 路径", func() {
			ui.TextInput(a.settingsS.Aria2).
				Placeholder("留空则从 PATH 查找").
				Style(s.Width(260), s.Height(32), s.FontSize(12)).
				OnChange(func() { a.settings.Aria2 = a.settingsS.Aria2.Peek() })

		})
	})

	ui.Field("aria2.conf 路径", func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.TextInput(a.settingsS.Aria2Conf).
				Placeholder("留空则读取 ~/.aria2/aria2.conf").
				Style(s.Grow(1), s.Height(32), s.FontSize(12)).
				OnChange(func() { a.settings.Aria2Conf = strings.TrimSpace(a.settingsS.Aria2Conf.Peek()) })
			ui.Button("选择…").Style(s.Height(32)).OnClick(a.ChooseAria2Conf)
		})
	})

	ui.Field("RPC Secret", func() {
		ui.TextInput(a.settingsS.Secret).
			Password(true).
			Style(s.Grow(1), s.Height(32), s.FontSize(12)).
			OnChange(func() { a.settings.Secret = a.settingsS.Secret.Peek() })
	})

	ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Button("测试连接").Style(s.Height(32)).OnClick(a.TestConnection)
	})

	ui.Row().Style(s.Padding(8, 10), s.Radius(8), s.Background(p.WarningSoft)).Children(func() {
		ui.Text("保存后会自动重新连接 aria2；未完成的任务会从会话中恢复。").
			Style(s.FontSize(11), s.TextColor(p.Warning))
	})
}

func (a *App) settingsSpeed() {
	p := a.palette()
	a.settingsHeading("速度与队列", "0 表示不限速；可以写 5M、1.5M 这样的值。")

	ui.Row().Style(s.Gap(16)).Children(func() {
		ui.Field("全局下载限速", func() {
			ui.TextInput(a.settingsS.GlobalDown).
				Placeholder("0").
				Style(s.Width(150), s.Height(32), s.FontSize(12)).
				OnChange(func() { a.settings.GlobalDown = a.settingsS.GlobalDown.Peek() })
		})
		ui.Field("全局上传限速", func() {
			ui.TextInput(a.settingsS.GlobalUp).
				Placeholder("0").
				Style(s.Width(150), s.Height(32), s.FontSize(12)).
				OnChange(func() { a.settings.GlobalUp = a.settingsS.GlobalUp.Peek() })
		})
	})

	ui.Field("同时下载数", func() {
		ui.NumberInput(a.settingsS.MaxConcurrent, 1, 16, 1).
			Style(s.Width(100), s.Height(32)).
			OnChange(func() { a.settings.MaxConcurrent = int(a.settingsS.MaxConcurrent.Peek()) })
	})

	ui.Row().Style(s.Gap(16)).Children(func() {
		ui.Field("单任务连接数", func() {
			ui.NumberInput(a.settingsS.Split, 1, 64, 1).
				Style(s.Width(100), s.Height(32)).
				OnChange(func() { a.settings.Split = int(a.settingsS.Split.Peek()) })
		})
		ui.Field("每服务器连接数", func() {
			ui.NumberInput(a.settingsS.MaxConnPerSrv, 1, 16, 1).
				Style(s.Width(100), s.Height(32)).
				OnChange(func() { a.settings.MaxConnPerSrv = int(a.settingsS.MaxConnPerSrv.Peek()) })
		})
	})
	ui.Field("分段大小", func() {
		ui.Column().Style(s.Gap(4)).Children(func() {
			a.minSplitField(a.settingsS.MinSplitSize, func(v string) { a.settings.MinSplitSize = v })
			ui.Text("aria2 不会把小于 2×分段大小的剩余区间再切开。值越小，连接越不容易提前减少；范围 1M–1024M。").
				Style(s.FontSize(10.5), s.TextColor(p.Faint), s.MaxLines(2))
		})
	})
	ui.Text("单服务器最多 16 条连接；分段大小只影响连接能维持多久，不改变这个上限。").
		Style(s.FontSize(10.5), s.TextColor(p.Faint), s.MaxLines(2))
}

var minSplitPresets = []struct{ label, size string }{
	{"保守 20M", "20M"},
	{"均衡 4M", "4M"},
	{"极速 1M", "1M"},
}

// minSplitField renders the --min-split-size input with presets. A smaller
// value lets aria2 split the remaining ranges further, so connections stay
// busy longer.
func (a *App) minSplitField(value *ui.Signal[string], apply func(string)) {
	p := a.palette()
	ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
		for _, preset := range minSplitPresets {
			size := preset.size
			b := ui.Button(preset.label).Style(s.Height(30), s.Padding(0, 10, 0, 10),
				s.Radius(7),
				s.Background(func() s.Color {
					if sameSize(value.Get(), size) {
						return p.AccentSoft
					}
					return s.Transparent
				}),
				s.BorderWidth(func() float32 {
					if sameSize(value.Get(), size) {
						return 1
					}
					return 0
				}),
				s.BorderColor(func() s.Color {
					if sameSize(value.Get(), size) {
						return p.Accent.Alpha(0.45)
					}
					return s.Transparent
				}),
				s.TextColor(func() s.Color {
					if sameSize(value.Get(), size) {
						return p.Accent
					}
					return p.Text
				}))
			b.OnClick(func() {
				value.Set(size)
				apply(size)
			})
		}
		ui.TextInput(value).Placeholder("如 4M").
			Style(s.Width(90), s.Height(30), s.FontSize(12)).
			OnChange(func() { apply(value.Peek()) })
	})
}

// sameSize reports whether two size strings mean the same byte count.
func sameSize(x, y string) bool {
	a, err := ParseSize(x)
	if err != nil {
		return false
	}
	b, err := ParseSize(y)
	return err == nil && a == b
}

func (a *App) settingsNetwork() {
	a.settingsHeading("网络", "代理和请求头会应用到新添加的任务。")

	ui.Field("代理", func() {
		ui.TextInput(a.settingsS.Proxy).
			Placeholder("http://127.0.0.1:7890 或 socks5://…").
			Style(s.Grow(1), s.Height(32), s.FontSize(12)).
			OnChange(func() { a.settings.Proxy = a.settingsS.Proxy.Peek() })

	})
	ui.Row().Style(s.Gap(16)).Children(func() {
		ui.Field("代理用户名", func() {
			ui.TextInput(a.settingsS.ProxyUser).
				Style(s.Width(180), s.Height(32), s.FontSize(12)).
				OnChange(func() { a.settings.ProxyUser = a.settingsS.ProxyUser.Peek() })
		})
		ui.Field("代理密码", func() {
			ui.TextInput(a.settingsS.ProxyPass).Password(true).
				Style(s.Width(180), s.Height(32), s.FontSize(12)).
				OnChange(func() { a.settings.ProxyPass = a.settingsS.ProxyPass.Peek() })
		})
	})
	ui.Field("默认 User-Agent", func() {
		ui.TextInput(a.settingsS.UserAgent).
			Placeholder("留空则使用 aria2 默认值").
			Style(s.Grow(1), s.Height(32), s.FontSize(12)).
			OnChange(func() { a.settings.UserAgent = a.settingsS.UserAgent.Peek() })

	})
}

func (a *App) settingsAppearance() {
	p := a.palette()
	a.settingsHeading("外观", "清新浅色是默认主题，也可以跟随系统或使用深色。")

	ui.Field("主题", func() {
		ui.Select(a.settingsS.Theme, themeLabels).
			Style(s.Width(180), s.Height(32)).
			OnChange(func() {
				a.settings.Theme = pickValue(themeValues, indexOf(themeLabels, a.settingsS.Theme.Peek()), a.settings.Theme)
			})
	})

	a.switchRow("显示详情面板", "在任务列表右侧显示进度、曲线和分片。", a.settingsS.ShowDetail, func(v bool) { a.settings.ShowDetail = v })
	ui.Text("提示：详情面板的宽度可以直接拖动中间的分隔条调整。").
		Style(s.FontSize(11), s.TextColor(p.Faint))
}

func (a *App) settingsAdvanced() {
	p := a.palette()
	a.settingsHeading("高级", "诊断信息和维护操作。")

	ui.Row().Style(s.Gap(8)).Children(func() {
		ui.Button("打开配置目录").Style(s.Height(32)).OnClick(a.OpenDataDir)
		ui.Button("打开 aria2 日志").Style(s.Height(32)).OnClick(a.OpenLog)
		ui.Button("重启应用").Style(s.Height(32)).OnClick(a.Restart)
		ui.Button("恢复默认设置").Style(s.Height(32)).OnClick(a.RestoreDefaultSettings)
	})

	ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(p.Border))
	ui.Text("记录").Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(p.Text))
	ui.Field("历史记录保留数量", func() {
		ui.NumberInput(a.settingsS.HistoryLimit, float64(historyLimitMin), float64(historyLimitMax), 50).
			Style(s.Width(120), s.Height(32)).
			OnChange(func() { a.settings.HistoryLimit = int(a.settingsS.HistoryLimit.Peek()) })
	})
	ui.Textf("保留最近多少条完成、失败记录；超出后删除最旧的，范围 %d–%d 条。", historyLimitMin, historyLimitMax).
		Style(s.FontSize(10.5), s.TextColor(p.Faint))
	ui.Text("清空列表里的完成、失败记录，以及 aria2 的下载结果。已下载的文件不会被删除。").
		Style(s.FontSize(11), s.TextColor(p.Muted))
	ui.Button("清空完成记录").Style(s.Height(32), s.TextColor(p.Danger), s.BorderWidth(1), s.BorderColor(p.Danger.Alpha(0.35))).OnClick(func() {
		a.settingsOpen.Set(false)
		a.ClearFinished()
	})

	ui.Box().Style(s.Height(1), s.Width(s.Fill), s.Background(p.Border))
	ui.Text("关于 BT").Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(p.Text))
	ui.Text("AriaGo 专注于 HTTP / HTTPS / FTP / SFTP 和 Metalink。BT、Magnet 和 .torrent 不在支持范围内。").
		Style(s.FontSize(11), s.TextColor(p.Muted))
}

func (a *App) settingsAbout() {
	p := a.palette()
	ui.Text("AriaGo").Style(s.FontSize(20), s.FontWeight(s.Bold), s.TextColor(p.Text))
	ui.Text("一个清新、原生、专注本机的 aria2 下载管理器。").Style(s.FontSize(12), s.TextColor(p.Muted))
	ui.Column().Style(s.Padding(14), s.Gap(6), s.Radius(10), s.Background(p.Panel), s.BorderWidth(1), s.BorderColor(p.Border)).Children(func() {
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Text("AriaGo 版本").Style(s.FontSize(11.5), s.TextColor(p.Muted), s.Width(96))
			ui.Text(mygoVersion()).Style(s.FontSize(11.5), s.TextColor(p.Text))
		})
		ui.Row().Style(s.Gap(8)).Children(func() {
			ui.Text("aria2 版本").Style(s.FontSize(11.5), s.TextColor(p.Muted), s.Width(96))
			ui.Text(func() string {
				a.rev.Get()
				v := a.rpcVersion()
				if v == "" {
					v = "未连接"
				}
				return v
			}).Style(s.FontSize(11.5), s.TextColor(p.Text))
		})
	})
}

func (a *App) switchRow(title, desc string, value *ui.Signal[bool], apply func(bool)) {
	p := a.palette()
	ui.Row().Style(s.Align(s.Center), s.Gap(12)).Children(func() {
		label := ui.Column().Style(s.Grow(1), s.Gap(2)).OnClick(func() {
			v := !value.Peek()
			value.Set(v)
			apply(v)
		})
		label.Children(func() {
			ui.Text(title).Style(s.FontSize(12), s.TextColor(p.Text))
			ui.Text(desc).Style(s.FontSize(10.5), s.TextColor(p.Muted))
		})
		ui.Switch(value, "").Label(title).OnChange(func() { apply(value.Peek()) })
	})
}

func indexOf(list []string, v string) int {
	for i, s := range list {
		if s == v {
			return i
		}
	}
	return -1
}

func pickLabel(labels []string, i int) string {
	if i < 0 || i >= len(labels) {
		if len(labels) == 0 {
			return ""
		}
		return labels[0]
	}
	return labels[i]
}

func pickValue(values []string, i int, fallback string) string {
	if i < 0 || i >= len(values) {
		return fallback
	}
	return values[i]
}

func mygoVersion() string {
	if v := mygo.App.Version(); v != "" {
		return v
	}
	return "dev"
}
