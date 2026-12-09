package app

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (a *App) addDialog(c *ui.Context) {
	if !a.addOpen {
		return
	}
	p := a.palette()
	editing := a.editGID != ""
	title, submit := "新建下载", "开始下载"
	if editing {
		title, submit = "修改下载设置", "保存并续传"
	}
	ui.Modal(c, &a.addOpen, func() {
		ui.Column(c).Width(660).Padding(22).Gap(12).Background(p.Card).Radius(14).Border(1, p.Border).
			Shadow(0, 12, 30, 0, p.Shadow).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Children(func() {
				ui.Text(c, title).FontSize(17).Bold().TextColor(p.Text)
				ui.Spacer(c)
				ui.Button(c, "✕").Width(30).Height(28).Padding(0).Background(ui.Transparent).Border(0, ui.Transparent).
					TextColor(p.Muted).OnClick(a.CloseAdd)
			})

			ui.Scroll(c).MaxHeight(500).Shrink(0).Scrollbars(false).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Text(c, "下载链接").FontSize(12).Bold().TextColor(p.Text)
					ui.Text(c, "每行一个").FontSize(10.5).TextColor(p.Faint)
					ui.Spacer(c)
					if !editing {
						ui.Button(c, "粘贴").Height(26).OnClick(a.PasteClipboard)
						ui.Button(c, "导入 Metalink…").Height(26).OnClick(a.ImportMetalink)
					}
				})
				links := ui.TextArea(c, &a.add.URLs).Height(108).
					Placeholder("https://example.com/file.zip\nhttps://example.com/another.iso").
					FontSize(12.5).Border(1, p.Border).Radius(10).AutoFocus()
				if editing {
					links.ReadOnly(true)
				}
				if editing {
					ui.Text(c, "保存后会停止当前任务，并用原文件继续下载；链接不可修改。").
						FontSize(10.5).TextColor(p.Faint)
				} else {
					ui.Text(c, "支持 HTTP / HTTPS / FTP / SFTP。当前版本不支持 BT、Magnet 和 .torrent。").
						FontSize(10.5).TextColor(p.Faint)
				}

				ui.Field(c, "保存到", func() {
					ui.Row(c).Gap(8).Children(func() {
						ui.TextInput(c, &a.add.Dir).Grow(1).Height(34).FontSize(12)
						if dirs := a.addDirChoices(); len(dirs) > 1 {
							ui.PopoverMenuButton(c, "最近", func(m *ui.Menu) {
								for _, d := range dirs {
									dir := d
									if m.Item(ShortPath(dir)).Chosen() {
										a.add.Dir = dir
									}
								}
							}).Height(34)
						}
						ui.Button(c, "选择…").Height(34).OnClick(a.ChooseAddDir)
					})
				})

				ui.Row(c).Gap(12).Children(func() {
					ui.Field(c, "文件名（可选）", func() {
						ui.TextInput(c, &a.add.Out).Grow(1).Height(34).FontSize(12).
							Placeholder("留空则按服务器返回的文件名")
					}).Grow(1)
					ui.Field(c, "连接数", func() {
						split := float64(a.add.Split)
						ui.NumberInput(c, &split, 1, 64, 1).Width(90).Height(34)
						a.add.Split = int(split)
					})
					ui.Field(c, "每服务器连接数", func() {
						conn := float64(a.add.MaxConn)
						ui.NumberInput(c, &conn, 1, 16, 1).Width(100).Height(34)
						a.add.MaxConn = int(conn)
					})
					ui.Field(c, "限速（可选）", func() {
						ui.TextInput(c, &a.add.Speed).Width(110).Height(34).FontSize(12).Placeholder("如 5M")
					})
				})

				ui.Field(c, "分段大小", func() {
					ui.Column(c).Gap(4).Children(func() {
						a.minSplitField(c, &a.add.MinSplit)
						ui.Text(c, "越小越能把剩余部分再切开，连接更持久；范围 1M–1024M。").
							FontSize(10.5).TextColor(p.Faint)
					})
				})

				ui.Row(c).Gap(18).Children(func() {
					if !editing {
						ui.Checkbox(c, &a.add.Mirror, "多行合并为同一任务的镜像")
					}
					ui.Checkbox(c, &a.add.StartPaused, "添加后暂停")
				})

				ui.Collapsible(c, "高级选项", &a.add.Advanced, func() {
					ui.Field(c, "Referer", func() {
						ui.TextInput(c, &a.add.Referer).Grow(1).Height(32).FontSize(12)
					})
					ui.Field(c, "Cookie", func() {
						ui.TextInput(c, &a.add.Cookie).Grow(1).Height(32).FontSize(12)
					})
					ui.Field(c, "User-Agent", func() {
						ui.TextInput(c, &a.add.UserAgent).Grow(1).Height(32).FontSize(12)
					})
					ui.Row(c).Gap(12).Children(func() {
						ui.Field(c, "HTTP 用户名", func() {
							ui.TextInput(c, &a.add.User).Grow(1).Height(32).FontSize(12)
						}).Grow(1)
						ui.Field(c, "HTTP 密码", func() {
							ui.TextInput(c, &a.add.Pass).Grow(1).Height(32).FontSize(12).Password()
						}).Grow(1)
					})
					ui.Row(c).Gap(12).Children(func() {
						ui.Field(c, "FTP 用户名", func() {
							ui.TextInput(c, &a.add.FTPUser).Grow(1).Height(32).FontSize(12)
						}).Grow(1)
						ui.Field(c, "FTP 密码", func() {
							ui.TextInput(c, &a.add.FTPPass).Grow(1).Height(32).FontSize(12).Password()
						}).Grow(1)
					})
					ui.Field(c, "代理", func() {
						ui.TextInput(c, &a.add.Proxy).Grow(1).Height(32).FontSize(12).
							Placeholder("如 http://127.0.0.1:7890")
					})
					ui.Row(c).Gap(12).Children(func() {
						ui.Field(c, "代理用户名", func() {
							ui.TextInput(c, &a.add.ProxyUser).Grow(1).Height(32).FontSize(12)
						}).Grow(1)
						ui.Field(c, "代理密码", func() {
							ui.TextInput(c, &a.add.ProxyPass).Grow(1).Height(32).FontSize(12).Password()
						}).Grow(1)
					})
				})

				if a.add.Error != "" {
					ui.Text(c, a.add.Error).FontSize(11.5).TextColor(p.Danger)
				}
			})

			ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Spacer(c)
				ui.Button(c, "取消").Height(34).OnClick(a.CloseAdd)
				ui.PrimaryButton(c, submit).Height(34).PaddingX(18).OnClick(a.SubmitAdd)
			})
		})
	})
}

func (a *App) confirmDialog(c *ui.Context) {
	if !a.confirmOpen {
		return
	}
	p := a.palette()
	ui.Modal(c, &a.confirmOpen, func() {
		ui.Column(c).Width(430).Padding(22).Gap(12).Background(p.Card).Radius(14).Border(1, p.Border).
			Shadow(0, 12, 30, 0, p.Shadow).Children(func() {
			ui.Text(c, a.confirmTitle).FontSize(16).Bold().TextColor(p.Text)
			ui.Text(c, a.confirmBody).FontSize(12).TextColor(p.Muted).Lines(1, 4)
			if a.confirmShowFiles {
				ui.Checkbox(c, &a.confirmRemoveFiles, "同时删除已下载的文件和 .aria2 控制文件")
			}
			ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Spacer(c)
				ui.Button(c, "取消").Height(34).OnClick(a.CloseConfirm)
				if a.confirmDanger {
					ui.Button(c, "确定").Height(34).TextColor(p.Danger).
						Border(1, p.Danger.Alpha(0.4)).OnClick(a.ConfirmAction)
				} else {
					ui.PrimaryButton(c, "确定").Height(34).OnClick(a.ConfirmAction)
				}
			})
		})
	})
}

// OpenSettingsTab opens settings at one section.
func (a *App) OpenSettingsTab(tab string) {
	a.OpenSettings()
	a.settingsTab = tab
}

func (a *App) settingsDialog(c *ui.Context) {
	if !a.settingsOpen {
		return
	}
	p := a.palette()
	ui.Modal(c, &a.settingsOpen, func() {
		ui.Column(c).Width(860).Height(640).Background(p.Card).Radius(14).Border(1, p.Border).
			Shadow(0, 16, 36, 0, p.Shadow).Children(func() {
			ui.Row(c).Height(56).PaddingX(20).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "设置").FontSize(17).Bold().TextColor(p.Text)
				ui.Spacer(c)
				ui.Button(c, "✕").Width(30).Height(28).Padding(0).Background(ui.Transparent).Border(0, ui.Transparent).
					TextColor(p.Muted).OnClick(a.CloseSettings)
			})
			ui.Box(c).Height(1).FillWidth().Background(p.Border)

			ui.Row(c).Grow(1).Children(func() {
				ui.Sidebar(c, &a.settingsTab, func() {
					ui.SidebarItem(c, "general", nil, "通用")
					ui.SidebarItem(c, "connection", nil, "连接")
					ui.SidebarItem(c, "speed", nil, "速度")
					ui.SidebarItem(c, "network", nil, "网络")
					ui.SidebarItem(c, "appearance", nil, "外观")
					ui.SidebarItem(c, "advanced", nil, "高级")
					ui.SidebarItem(c, "about", nil, "关于")
				}).Width(170).FillHeight()
				ui.Box(c).Width(1).FillHeight().Background(p.Border)
				ui.Scroll(c).Grow(1).FillHeight().Justify(ui.Start).Padding(20, 24).Gap(14).Scrollbars(true).Children(func() {
					switch a.settingsTab {
					case "connection":
						a.settingsConnection(c)
					case "speed":
						a.settingsSpeed(c)
					case "network":
						a.settingsNetwork(c)
					case "appearance":
						a.settingsAppearance(c)
					case "advanced":
						a.settingsAdvanced(c)
					case "about":
						a.settingsAbout(c)
					default:
						a.settingsGeneral(c)
					}
				})
			})

			ui.Box(c).Height(1).FillWidth().Background(p.Border)
			ui.Row(c).Height(58).PaddingX(20).AlignItems(ui.Center).Gap(8).Children(func() {
				if a.settingsMsg != "" {
					color := p.Accent
					if a.settingsErr {
						color = p.Danger
					}
					ui.Text(c, a.settingsMsg).FontSize(11).TextColor(color).SingleLine().Ellipsis("…").Grow(1)
				} else {
					ui.Spacer(c)
				}
				if a.settingsBusy {
					ui.Button(c, "取消").Height(34).Disabled(true)
					ui.PrimaryButton(c, "应用中…").Height(34).PaddingX(18).Disabled(true)
				} else {
					ui.Button(c, "取消").Height(34).OnClick(a.CloseSettings)
					ui.PrimaryButton(c, "保存").Height(34).PaddingX(18).OnClick(a.SaveSettings)
				}
			})
		})
	})
}

func (a *App) settingsGeneral(c *ui.Context) {
	p := a.palette()
	ui.Text(c, "通用").FontSize(16).Bold().TextColor(p.Text)
	ui.Text(c, "下载位置、文件分配和日常行为。").FontSize(11.5).TextColor(p.Muted)

	ui.Field(c, "下载目录", func() {
		ui.Row(c).Gap(8).Children(func() {
			ui.TextInput(c, &a.settings.DownloadDir).Grow(1).Height(34).FontSize(12)
			ui.Button(c, "选择…").Height(34).OnClick(a.ChooseSettingsDir)
		})
	})

	ui.Field(c, "文件预分配", func() {
		labels := []string{"不预分配", "预分配", "截断", "快速分配"}
		values := []string{"none", "prealloc", "trunc", "falloc"}
		label := labels[indexOf(values, a.settings.FileAlloc)]
		ui.Select(c, &label, labels).Width(180).Height(32)
		a.settings.FileAlloc = values[indexOf(labels, label)]
	})
	ui.Text(c, "不预分配不会预先占用磁盘空间；但多连接下载时 aria2 仍会创建一个逻辑大小等于文件大小的稀疏文件，用 du 查看实际占用。").
		FontSize(10.5).TextColor(p.Faint).Lines(1, 3)

	ui.Row(c).Gap(16).Children(func() {
		ui.Field(c, "失败重试次数", func() {
			v := float64(a.settings.MaxTries)
			ui.NumberInput(c, &v, 0, 20, 1).Width(100).Height(32)
			a.settings.MaxTries = int(v)
		})
		ui.Field(c, "超时（秒）", func() {
			v := float64(a.settings.Timeout)
			ui.NumberInput(c, &v, 5, 600, 5).Width(100).Height(32)
			a.settings.Timeout = int(v)
		})
	})

	ui.Box(c).Height(1).FillWidth().Background(p.Border)
	ui.Text(c, "行为").FontSize(12).Bold().TextColor(p.Text)
	ui.Row(c).Gap(24).AlignItems(ui.Start).Children(func() {
		ui.Column(c).Grow(1).Gap(8).Children(func() {
			a.switchRow(c, "添加后暂停", "新任务加入队列但不立即开始。", &a.settings.StartPaused)
			a.switchRow(c, "完成后通知", "下载完成时显示系统通知。", &a.settings.NotifyComplete)
			a.switchRow(c, "失败时通知", "任务出错时显示系统通知。", &a.settings.NotifyError)
		})
		ui.Column(c).Grow(1).Gap(8).Children(func() {
			a.switchRow(c, "关闭到托盘", "关闭窗口时隐藏到托盘，而不是退出。", &a.settings.CloseToTray)
			a.switchRow(c, "开机自启", "登录桌面后自动启动 AriaGo。", &a.settings.AutoStart)
		})
	})
}

func (a *App) settingsConnection(c *ui.Context) {
	p := a.palette()
	ui.Text(c, "连接").FontSize(16).Bold().TextColor(p.Text)
	ui.Text(c, "AriaGo 默认优先连接本机已有的 aria2；没有时自动启动一个受管理的 aria2c。").FontSize(11.5).TextColor(p.Muted)

	ui.Field(c, "启动方式", func() {
		labels := []string{"自动（推荐）", "始终由 AriaGo 启动", "仅连接已有 aria2"}
		values := []string{ModeAuto, ModeManaged, ModeAttach}
		label := labels[indexOf(values, a.settings.Mode)]
		ui.Select(c, &label, labels).Width(240).Height(32)
		a.settings.Mode = values[indexOf(labels, label)]
	})

	ui.Row(c).Gap(16).Children(func() {
		ui.Field(c, "RPC 端口", func() {
			v := float64(a.settings.Port)
			ui.NumberInput(c, &v, 1024, 65535, 1).Width(110).Height(32)
			a.settings.Port = int(v)
		})
		ui.Field(c, "aria2c 路径", func() {
			ui.TextInput(c, &a.settings.Aria2).Width(260).Height(32).FontSize(12).
				Placeholder("留空则从 PATH 查找")
		})
	})

	ui.Field(c, "RPC Secret", func() {
		ui.TextInput(c, &a.settings.Secret).Grow(1).Height(32).FontSize(12).Password()
	})

	ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Button(c, "测试连接").Height(32).OnClick(a.TestConnection)
	})

	ui.Row(c).Padding(8, 10).Radius(8).Background(p.WarningSoft).Children(func() {
		ui.Text(c, "保存后会自动重新连接 aria2；未完成的任务会从会话中恢复。").
			FontSize(11).TextColor(p.Warning)
	})
}

func (a *App) settingsSpeed(c *ui.Context) {
	p := a.palette()
	ui.Text(c, "速度与队列").FontSize(16).Bold().TextColor(p.Text)
	ui.Text(c, "0 表示不限速；可以写 5M、1.5M 这样的值。").FontSize(11.5).TextColor(p.Muted)

	ui.Row(c).Gap(16).Children(func() {
		ui.Field(c, "全局下载限速", func() {
			ui.TextInput(c, &a.settings.GlobalDown).Width(150).Height(32).FontSize(12).Placeholder("0")
		})
		ui.Field(c, "全局上传限速", func() {
			ui.TextInput(c, &a.settings.GlobalUp).Width(150).Height(32).FontSize(12).Placeholder("0")
		})
	})

	ui.Field(c, "同时下载数", func() {
		v := float64(a.settings.MaxConcurrent)
		ui.NumberInput(c, &v, 1, 16, 1).Width(100).Height(32)
		a.settings.MaxConcurrent = int(v)
	})

	ui.Row(c).Gap(16).Children(func() {
		ui.Field(c, "单任务连接数", func() {
			v := float64(a.settings.Split)
			ui.NumberInput(c, &v, 1, 64, 1).Width(100).Height(32)
			a.settings.Split = int(v)
		})
		ui.Field(c, "每服务器连接数", func() {
			v := float64(a.settings.MaxConnPerSrv)
			ui.NumberInput(c, &v, 1, 16, 1).Width(100).Height(32)
			a.settings.MaxConnPerSrv = int(v)
		})
	})
	ui.Field(c, "分段大小", func() {
		ui.Column(c).Gap(4).Children(func() {
			a.minSplitField(c, &a.settings.MinSplitSize)
			ui.Text(c, "aria2 不会把小于 2×分段大小的剩余区间再切开。值越小，连接越不容易提前减少；范围 1M–1024M。").
				FontSize(10.5).TextColor(p.Faint).Lines(1, 2)
		})
	})
	ui.Text(c, "单服务器最多 16 条连接；分段大小只影响连接能维持多久，不改变这个上限。").
		FontSize(10.5).TextColor(p.Faint).Lines(1, 2)
}

var minSplitPresets = []struct{ label, size string }{
	{"保守 20M", "20M"},
	{"均衡 4M", "4M"},
	{"极速 1M", "1M"},
}

// minSplitField renders the --min-split-size input with presets. A smaller
// value lets aria2 split the remaining ranges further, so connections stay
// busy longer.
func (a *App) minSplitField(c *ui.Context, value *string) {
	p := a.palette()
	ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
		for _, preset := range minSplitPresets {
			size := preset.size
			b := ui.Button(c, preset.label).Height(30).PaddingX(10)
			if sameSize(*value, size) {
				b = b.Background(p.AccentSoft).Border(1, p.Accent.Alpha(0.45)).TextColor(p.Accent)
			}
			b.OnClick(func() { *value = size })
		}
		ui.TextInput(c, value).Width(90).Height(30).FontSize(12).Placeholder("如 4M")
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

func (a *App) settingsNetwork(c *ui.Context) {
	p := a.palette()
	ui.Text(c, "网络").FontSize(16).Bold().TextColor(p.Text)
	ui.Text(c, "代理和请求头会应用到新添加的任务。").FontSize(11.5).TextColor(p.Muted)

	ui.Field(c, "代理", func() {
		ui.TextInput(c, &a.settings.Proxy).Grow(1).Height(32).FontSize(12).
			Placeholder("http://127.0.0.1:7890 或 socks5://…")
	})
	ui.Row(c).Gap(16).Children(func() {
		ui.Field(c, "代理用户名", func() {
			ui.TextInput(c, &a.settings.ProxyUser).Width(180).Height(32).FontSize(12)
		})
		ui.Field(c, "代理密码", func() {
			ui.TextInput(c, &a.settings.ProxyPass).Width(180).Height(32).FontSize(12).Password()
		})
	})
	ui.Field(c, "默认 User-Agent", func() {
		ui.TextInput(c, &a.settings.UserAgent).Grow(1).Height(32).FontSize(12).
			Placeholder("留空则使用 aria2 默认值")
	})
}

func (a *App) settingsAppearance(c *ui.Context) {
	p := a.palette()
	ui.Text(c, "外观").FontSize(16).Bold().TextColor(p.Text)
	ui.Text(c, "清新浅色是默认主题，也可以跟随系统或使用深色。").FontSize(11.5).TextColor(p.Muted)

	ui.Field(c, "主题", func() {
		labels := []string{"跟随系统", "浅色", "深色"}
		values := []string{ThemeSystem, ThemeLight, ThemeDark}
		label := labels[indexOf(values, a.settings.Theme)]
		ui.Select(c, &label, labels).Width(180).Height(32)
		a.settings.Theme = values[indexOf(labels, label)]
	})

	a.switchRow(c, "显示详情面板", "在任务列表右侧显示进度、曲线和分片。", &a.settings.ShowDetail)
	ui.Text(c, "提示：详情面板的宽度可以直接拖动中间的分隔条调整。").
		FontSize(11).TextColor(p.Faint)
}

func (a *App) settingsAdvanced(c *ui.Context) {
	p := a.palette()
	ui.Text(c, "高级").FontSize(16).Bold().TextColor(p.Text)
	ui.Text(c, "诊断信息和维护操作。").FontSize(11.5).TextColor(p.Muted)

	ui.Row(c).Gap(8).Children(func() {
		ui.Button(c, "打开配置目录").Height(32).OnClick(a.OpenDataDir)
		ui.Button(c, "打开 aria2 日志").Height(32).OnClick(a.OpenLog)
		ui.Button(c, "重启应用").Height(32).OnClick(a.Restart)
		ui.Button(c, "恢复默认设置").Height(32).OnClick(a.RestoreDefaultSettings)
	})

	ui.Box(c).Height(1).FillWidth().Background(p.Border)
	ui.Text(c, "记录").FontSize(12).Bold().TextColor(p.Text)
	ui.Field(c, "历史记录保留数量", func() {
		v := float64(a.settings.HistoryLimit)
		ui.NumberInput(c, &v, float64(historyLimitMin), float64(historyLimitMax), 50).Width(120).Height(32)
		a.settings.HistoryLimit = int(v)
	})
	ui.Textf(c, "保留最近多少条完成、失败记录；超出后删除最旧的，范围 %d–%d 条。", historyLimitMin, historyLimitMax).
		FontSize(10.5).TextColor(p.Faint)
	ui.Text(c, "清空列表里的完成、失败记录，以及 aria2 的下载结果。已下载的文件不会被删除。").
		FontSize(11).TextColor(p.Muted)
	ui.Button(c, "清空完成记录").Height(32).TextColor(p.Danger).
		Border(1, p.Danger.Alpha(0.35)).OnClick(func() {
		a.settingsOpen = false
		a.ClearFinished()
	})

	ui.Box(c).Height(1).FillWidth().Background(p.Border)
	ui.Text(c, "关于 BT").FontSize(12).Bold().TextColor(p.Text)
	ui.Text(c, "AriaGo 专注于 HTTP / HTTPS / FTP / SFTP 和 Metalink。BT、Magnet 和 .torrent 不在支持范围内。").
		FontSize(11).TextColor(p.Muted)
}

func (a *App) settingsAbout(c *ui.Context) {
	p := a.palette()
	ui.Text(c, "AriaGo").FontSize(20).Bold().TextColor(p.Text)
	ui.Text(c, "一个清新、原生、专注本机的 aria2 下载管理器。").FontSize(12).TextColor(p.Muted)
	ui.Column(c).Padding(14).Gap(6).Radius(10).Background(p.Panel).Border(1, p.Border).Children(func() {
		ui.Row(c).Gap(8).Children(func() {
			ui.Text(c, "AriaGo 版本").FontSize(11.5).TextColor(p.Muted).Width(96)
			ui.Text(c, mygoVersion()).FontSize(11.5).TextColor(p.Text)
		})
		ui.Row(c).Gap(8).Children(func() {
			ui.Text(c, "aria2 版本").FontSize(11.5).TextColor(p.Muted).Width(96)
			v := a.rpcVersion()
			if v == "" {
				v = "未连接"
			}
			ui.Text(c, v).FontSize(11.5).TextColor(p.Text)
		})
	})
}

func (a *App) switchRow(c *ui.Context, title, desc string, value *bool) {
	p := a.palette()
	ui.Row(c).AlignItems(ui.Center).Gap(12).Children(func() {
		label := ui.Column(c).Grow(1).Gap(2).OnClick(func() {
			*value = !*value
			a.Redraw()
		})
		label.Children(func() {
			ui.Text(c, title).FontSize(12).TextColor(p.Text)
			ui.Text(c, desc).FontSize(10.5).TextColor(p.Muted)
		})
		ui.Switch(c, value).Label(title)
	})
}

func indexOf(list []string, v string) int {
	for i, s := range list {
		if s == v {
			return i
		}
	}
	return 0
}

func mygoVersion() string {
	if v := mygo.App.Version(); v != "" {
		return v
	}
	return "dev"
}
