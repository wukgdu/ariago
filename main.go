package main

import (
	_ "embed"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/wukgdu/ariago/internal/app"
)

//go:embed resources/icon.png
var iconPNG []byte

//go:embed resources/tray.png
var trayPNG []byte

var (
	mu      sync.Mutex
	current *app.App
	pending []string
)

func main() {
	mygo.App.SetName("AriaGo")

	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	mygo.App.OnSecondInstance(func(args []string, workingDir string) {
		mu.Lock()
		a := current
		mu.Unlock()
		if a == nil {
			for _, arg := range args {
				if openable(arg) {
					queue(arg)
				}
			}
			return
		}
		a.ShowMain()
		for _, arg := range args {
			if !openable(arg) {
				continue
			}
			if strings.HasPrefix(arg, "http://") || strings.HasPrefix(arg, "https://") ||
				strings.HasPrefix(arg, "ftp://") || strings.HasPrefix(arg, "sftp://") {
				a.HandleSecondInstance([]string{arg})
			} else {
				a.HandleOpenFile(arg)
			}
		}
	})
	mygo.App.OnOpenFile(func(path string) {
		mu.Lock()
		a := current
		mu.Unlock()
		if a == nil {
			queue(path)
			return
		}
		a.HandleOpenFile(path)
	})
	mygo.App.OnNotificationClick(func(id string) {
		mu.Lock()
		a := current
		mu.Unlock()
		if a != nil && strings.HasPrefix(id, "task:") {
			a.ShowMain()
		}
	})

	mygo.App.WhenReady(func() {
		setup()
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func setup() {
	dataDir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		log.Fatal(err)
	}
	downloads, err := mygo.App.Path(mygo.PathDownloads)
	if err != nil {
		downloads = dataDir
	}
	logs, err := mygo.App.Path(mygo.PathLogs)
	if err != nil {
		logs = dataDir
	}

	cfgPath := filepath.Join(dataDir, "config.json")
	def := app.DefaultConfig(dataDir, downloads, logs)
	cfg, err := app.LoadConfig(cfgPath, def)
	loadFailed := false
	if err != nil {
		log.Println("config:", err)
		if _, statErr := os.Stat(cfgPath); statErr == nil {
			bad := cfgPath + ".bad"
			_ = os.Remove(bad)
			if bErr := os.Rename(cfgPath, bad); bErr != nil {
				log.Println("backup config:", bErr)
			} else {
				log.Println("config backed up to", bad)
			}
		}
		cfg = def
		loadFailed = true
	}
	if err := app.MakeDirs(cfg); err != nil {
		log.Println("mkdir:", err)
	}
	if !loadFailed {
		if err := cfg.Save(cfgPath); err != nil {
			log.Println("save config:", err)
		}
	}

	a := app.New(cfg, cfgPath)
	a.ApplyThemeSource()
	if err := ensureDesktopEntry(iconPNG); err != nil {
		log.Println("desktop entry:", err)
	}

	mygo.Theme.OnUpdated(func() {
		if w := a.Win(); w != nil {
			w.Invalidate()
		}
	})

	win := mygo.NewWindow(mygo.WindowOptions{
		Title:           "AriaGo",
		Width:           1280,
		Height:          800,
		MinWidth:        1060,
		MinHeight:       680,
		StateKey:        "main",
		UseContentSize:  true,
		AutoHideMenuBar: true,
		Content:         ui.View(a.View),
	})
	if err := win.SetIcon(iconPNG); err != nil {
		log.Println("icon:", err)
	}
	if err := mygo.App.Dock.SetIcon(iconPNG); err != nil {
		log.Println("dock icon:", err)
	}
	win.OnClose(func(e *mygo.CloseEvent) {
		if a.Quitting() {
			return
		}
		if a.ShouldHideOnClose() {
			e.PreventDefault()
			a.SaveState()
			win.Hide()
			a.HiddenToTray()
		}
	})

	a.Attach(win)
	mu.Lock()
	current = a
	mu.Unlock()

	mygo.App.SetMenu(appMenu(a))
	setupTray(a)
	_ = mygo.App.SetOpenAtLogin(cfg.AutoStart)

	mu.Lock()
	queued := pending
	pending = nil
	mu.Unlock()
	for _, path := range queued {
		if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") ||
			strings.HasPrefix(path, "ftp://") || strings.HasPrefix(path, "sftp://") {
			a.HandleSecondInstance([]string{path})
		} else {
			a.HandleOpenFile(path)
		}
	}

	mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
		a.SetQuitting(true)
		a.SaveState()
	})
	mygo.App.OnQuit(func() {
		a.Shutdown()
	})
}

func appMenu(a *app.App) *mygo.Menu {
	show := func() {
		a.ShowMain()
	}
	return mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{Label: "文件", Submenu: []*mygo.MenuItem{
			{Label: "新建任务…", Accelerator: "CmdOrCtrl+N", Click: func(*mygo.MenuItem, *mygo.Window) {
				show()
				a.OpenAdd()
			}},
			{Label: "导入 Metalink…", Accelerator: "CmdOrCtrl+O", Click: func(*mygo.MenuItem, *mygo.Window) {
				show()
				a.ImportMetalink()
			}},
			mygo.Separator(),
			{Label: "设置…", Accelerator: "CmdOrCtrl+,", Click: func(*mygo.MenuItem, *mygo.Window) {
				show()
				a.OpenSettings()
			}},
			mygo.Separator(),
			{Role: mygo.RoleClose},
			{Role: mygo.RoleQuit},
		}},
		{Role: mygo.RoleEditMenu},
		{Label: "任务", Submenu: []*mygo.MenuItem{
			{Label: "暂停全部", Accelerator: "CmdOrCtrl+Shift+P", Click: func(*mygo.MenuItem, *mygo.Window) {
				a.PauseAll()
			}},
			{Label: "开始全部", Accelerator: "CmdOrCtrl+Shift+R", Click: func(*mygo.MenuItem, *mygo.Window) {
				a.ResumeAll()
			}},
			mygo.Separator(),
			{Label: "清空完成记录…", Click: func(*mygo.MenuItem, *mygo.Window) {
				a.ClearFinished()
			}},
		}},
		{Label: "视图", Submenu: []*mygo.MenuItem{
			{Label: "显示详情面板", Type: mygo.MenuItemCheckbox, Checked: a.ShowDetail(), Click: func(item *mygo.MenuItem, _ *mygo.Window) {
				a.SetShowDetail(item.Checked)
			}},
			mygo.Separator(),
			{Label: "刷新", Accelerator: "F5", Click: func(*mygo.MenuItem, *mygo.Window) {
				a.RefreshNow()
			}},
			{Role: mygo.RoleToggleFullScreen},
		}},
		{Role: mygo.RoleWindowMenu},
		{Label: "帮助", Submenu: []*mygo.MenuItem{
			{Label: "打开配置目录", Click: func(*mygo.MenuItem, *mygo.Window) { a.OpenDataDir() }},
			{Label: "打开 aria2 日志", Click: func(*mygo.MenuItem, *mygo.Window) { a.OpenLog() }},
			mygo.Separator(),
			{Label: "关于 AriaGo", Click: func(*mygo.MenuItem, *mygo.Window) { a.ShowAbout() }},
		}},
	})
}

func setupTray(a *app.App) {
	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID:      "ariago",
		Icon:    trayPNG,
		ToolTip: "AriaGo",
		Menu: mygo.NewMenu([]*mygo.MenuItem{
			{Label: "显示 AriaGo", Click: func(*mygo.MenuItem, *mygo.Window) { a.ShowMain() }},
			{Label: "新建任务…", Click: func(*mygo.MenuItem, *mygo.Window) {
				a.ShowMain()
				a.OpenAdd()
			}},
			mygo.Separator(),
			{Label: "全部暂停", Click: func(*mygo.MenuItem, *mygo.Window) { a.PauseAll() }},
			{Label: "全部开始", Click: func(*mygo.MenuItem, *mygo.Window) { a.ResumeAll() }},
			mygo.Separator(),
			{Role: mygo.RoleQuit},
		}),
	})
	if err != nil {
		log.Println("tray:", err)
		return
	}
	a.SetTray(tray)
}

func queue(path string) {
	mu.Lock()
	pending = append(pending, path)
	mu.Unlock()
}

func openable(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".metalink", ".meta4", ".metalink4", ".torrent", ".txt":
		return true
	}
	lower := strings.ToLower(path)
	return strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") ||
		strings.HasPrefix(lower, "ftp://") || strings.HasPrefix(lower, "sftp://")
}
