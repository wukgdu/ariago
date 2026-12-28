package app

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/wukgdu/ariago/internal/aria2"
)

// addSignals are the widgets' copy of the new-download form. The plain
// AddForm stays what the app works with; the widgets edit these and sync
// back as they change.
type addSignals struct {
	URLs, Dir, Out, MinSplit, Speed               *ui.Signal[string]
	Referer, Cookie, UserAgent, Proxy, User, Pass *ui.Signal[string]
	FTPUser, FTPPass, ProxyUser, ProxyPass        *ui.Signal[string]
	Split, MaxConn                                *ui.Signal[float64]
	Mirror, StartPaused, Advanced                 *ui.Signal[bool]
}

// settingsSignals are the settings widgets' values. Labels hold what a
// Select shows; the plain Config keeps the values it stands for.
type settingsSignals struct {
	DownloadDir, Aria2, Aria2Conf, Secret    *ui.Signal[string]
	FileAlloc, Mode, Theme                   *ui.Signal[string]
	GlobalDown, GlobalUp, MinSplitSize       *ui.Signal[string]
	Proxy, ProxyUser, ProxyPass, UserAgent   *ui.Signal[string]
	MaxTries, Timeout, Port, MaxConcurrent   *ui.Signal[float64]
	Split, MaxConnPerSrv, HistoryLimit       *ui.Signal[float64]
	StartPaused, NotifyComplete, NotifyError *ui.Signal[bool]
	CloseToTray, AutoStart, ShowDetail       *ui.Signal[bool]
}

// AddForm is the state of the new-download dialog.
type AddForm struct {
	URLs        string
	Dir         string
	Out         string
	Split       int
	MaxConn     int
	MinSplit    string
	Speed       string
	Mirror      bool
	StartPaused bool
	Referer     string
	Cookie      string
	UserAgent   string
	Proxy       string
	User        string
	Pass        string
	FTPUser     string
	FTPPass     string
	ProxyUser   string
	ProxyPass   string
	Advanced    bool
}

func (a *App) newAddForm() AddForm {
	return AddForm{
		Dir:         a.addDirDefault(),
		Split:       a.cfg.Split,
		MaxConn:     a.cfg.MaxConnPerSrv,
		MinSplit:    a.cfg.MinSplitSize,
		StartPaused: a.cfg.StartPaused,
	}
}

func (a *App) loadAddSignals() {
	f := a.add
	if a.addS.URLs == nil {
		s := &addSignals{}
		s.URLs = ui.NewSignal("")
		s.Dir = ui.NewSignal("")
		s.Out = ui.NewSignal("")
		s.MinSplit = ui.NewSignal("")
		s.Speed = ui.NewSignal("")
		s.Referer = ui.NewSignal("")
		s.Cookie = ui.NewSignal("")
		s.UserAgent = ui.NewSignal("")
		s.Proxy = ui.NewSignal("")
		s.User = ui.NewSignal("")
		s.Pass = ui.NewSignal("")
		s.FTPUser = ui.NewSignal("")
		s.FTPPass = ui.NewSignal("")
		s.ProxyUser = ui.NewSignal("")
		s.ProxyPass = ui.NewSignal("")
		s.Split = ui.NewSignal(float64(1))
		s.MaxConn = ui.NewSignal(float64(1))
		s.Mirror = ui.NewSignal(false)
		s.StartPaused = ui.NewSignal(false)
		s.Advanced = ui.NewSignal(false)
		a.addS = *s
	}
	a.addS.URLs.Set(f.URLs)
	a.addS.Dir.Set(f.Dir)
	a.addS.Out.Set(f.Out)
	a.addS.MinSplit.Set(f.MinSplit)
	a.addS.Speed.Set(f.Speed)
	a.addS.Referer.Set(f.Referer)
	a.addS.Cookie.Set(f.Cookie)
	a.addS.UserAgent.Set(f.UserAgent)
	a.addS.Proxy.Set(f.Proxy)
	a.addS.User.Set(f.User)
	a.addS.Pass.Set(f.Pass)
	a.addS.FTPUser.Set(f.FTPUser)
	a.addS.FTPPass.Set(f.FTPPass)
	a.addS.ProxyUser.Set(f.ProxyUser)
	a.addS.ProxyPass.Set(f.ProxyPass)
	a.addS.Split.Set(float64(f.Split))
	a.addS.MaxConn.Set(float64(f.MaxConn))
	a.addS.Mirror.Set(f.Mirror)
	a.addS.StartPaused.Set(f.StartPaused)
	a.addS.Advanced.Set(f.Advanced)
}

// addFormFromSignals reads what the widgets hold into a plain form, so a
// submit sees every edit even if its change handler has not run yet.
func (a *App) addFormFromSignals() AddForm {
	f := a.add
	f.URLs = a.addS.URLs.Peek()
	f.Dir = a.addS.Dir.Peek()
	f.Out = a.addS.Out.Peek()
	f.MinSplit = a.addS.MinSplit.Peek()
	f.Speed = a.addS.Speed.Peek()
	f.Referer = a.addS.Referer.Peek()
	f.Cookie = a.addS.Cookie.Peek()
	f.UserAgent = a.addS.UserAgent.Peek()
	f.Proxy = a.addS.Proxy.Peek()
	f.User = a.addS.User.Peek()
	f.Pass = a.addS.Pass.Peek()
	f.FTPUser = a.addS.FTPUser.Peek()
	f.FTPPass = a.addS.FTPPass.Peek()
	f.ProxyUser = a.addS.ProxyUser.Peek()
	f.ProxyPass = a.addS.ProxyPass.Peek()
	f.Split = int(a.addS.Split.Peek())
	f.MaxConn = int(a.addS.MaxConn.Peek())
	f.Mirror = a.addS.Mirror.Peek()
	f.StartPaused = a.addS.StartPaused.Peek()
	f.Advanced = a.addS.Advanced.Peek()
	return f
}

func (a *App) setAddError(msg string) {
	a.addErr.Set(msg)
}

func (a *App) loadSettingsSignals() {
	c := a.settings
	if a.settingsS.DownloadDir == nil {
		s := &settingsSignals{}
		s.DownloadDir = ui.NewSignal("")
		s.Aria2 = ui.NewSignal("")
		s.Aria2Conf = ui.NewSignal("")
		s.Secret = ui.NewSignal("")
		s.FileAlloc = ui.NewSignal("")
		s.Mode = ui.NewSignal("")
		s.Theme = ui.NewSignal("")
		s.GlobalDown = ui.NewSignal("")
		s.GlobalUp = ui.NewSignal("")
		s.MinSplitSize = ui.NewSignal("")
		s.Proxy = ui.NewSignal("")
		s.ProxyUser = ui.NewSignal("")
		s.ProxyPass = ui.NewSignal("")
		s.UserAgent = ui.NewSignal("")
		s.MaxTries = ui.NewSignal(float64(0))
		s.Timeout = ui.NewSignal(float64(0))
		s.Port = ui.NewSignal(float64(0))
		s.MaxConcurrent = ui.NewSignal(float64(0))
		s.Split = ui.NewSignal(float64(0))
		s.MaxConnPerSrv = ui.NewSignal(float64(0))
		s.HistoryLimit = ui.NewSignal(float64(0))
		s.StartPaused = ui.NewSignal(false)
		s.NotifyComplete = ui.NewSignal(false)
		s.NotifyError = ui.NewSignal(false)
		s.CloseToTray = ui.NewSignal(false)
		s.AutoStart = ui.NewSignal(false)
		s.ShowDetail = ui.NewSignal(false)
		a.settingsS = *s
	}
	a.settingsS.DownloadDir.Set(c.DownloadDir)
	a.settingsS.Aria2.Set(c.Aria2)
	a.settingsS.Aria2Conf.Set(c.Aria2Conf)
	a.settingsS.Secret.Set(c.Secret)
	a.settingsS.FileAlloc.Set(pickLabel(fileAllocLabels, indexOf(fileAllocValues, c.FileAlloc)))
	a.settingsS.Mode.Set(pickLabel(modeLabels, indexOf(modeValues, c.Mode)))
	a.settingsS.Theme.Set(pickLabel(themeLabels, indexOf(themeValues, c.Theme)))
	a.settingsS.GlobalDown.Set(c.GlobalDown)
	a.settingsS.GlobalUp.Set(c.GlobalUp)
	a.settingsS.MinSplitSize.Set(c.MinSplitSize)
	a.settingsS.Proxy.Set(c.Proxy)
	a.settingsS.ProxyUser.Set(c.ProxyUser)
	a.settingsS.ProxyPass.Set(c.ProxyPass)
	a.settingsS.UserAgent.Set(c.UserAgent)
	a.settingsS.MaxTries.Set(float64(c.MaxTries))
	a.settingsS.Timeout.Set(float64(c.Timeout))
	a.settingsS.Port.Set(float64(c.Port))
	a.settingsS.MaxConcurrent.Set(float64(c.MaxConcurrent))
	a.settingsS.Split.Set(float64(c.Split))
	a.settingsS.MaxConnPerSrv.Set(float64(c.MaxConnPerSrv))
	a.settingsS.HistoryLimit.Set(float64(c.HistoryLimit))
	a.settingsS.StartPaused.Set(c.StartPaused)
	a.settingsS.NotifyComplete.Set(c.NotifyComplete)
	a.settingsS.NotifyError.Set(c.NotifyError)
	a.settingsS.CloseToTray.Set(c.CloseToTray)
	a.settingsS.AutoStart.Set(c.AutoStart)
	a.settingsS.ShowDetail.Set(c.ShowDetail)
}

// settingsFromSignals reads the settings widgets into a Config, so Save
// sees the values as typed or toggled.
func (a *App) settingsFromSignals() Config {
	s := a.settingsS
	c := a.settings
	c.DownloadDir = s.DownloadDir.Peek()
	c.Aria2 = s.Aria2.Peek()
	c.Aria2Conf = strings.TrimSpace(s.Aria2Conf.Peek())
	c.Secret = s.Secret.Peek()
	c.FileAlloc = pickValue(fileAllocValues, indexOf(fileAllocLabels, s.FileAlloc.Peek()), c.FileAlloc)
	c.Mode = pickValue(modeValues, indexOf(modeLabels, s.Mode.Peek()), c.Mode)
	c.Theme = pickValue(themeValues, indexOf(themeLabels, s.Theme.Peek()), c.Theme)
	c.GlobalDown = s.GlobalDown.Peek()
	c.GlobalUp = s.GlobalUp.Peek()
	c.MinSplitSize = s.MinSplitSize.Peek()
	c.Proxy = s.Proxy.Peek()
	c.ProxyUser = s.ProxyUser.Peek()
	c.ProxyPass = s.ProxyPass.Peek()
	c.UserAgent = s.UserAgent.Peek()
	c.MaxTries = int(s.MaxTries.Peek())
	c.Timeout = int(s.Timeout.Peek())
	c.Port = int(s.Port.Peek())
	c.MaxConcurrent = int(s.MaxConcurrent.Peek())
	c.Split = int(s.Split.Peek())
	c.MaxConnPerSrv = int(s.MaxConnPerSrv.Peek())
	c.HistoryLimit = int(s.HistoryLimit.Peek())
	c.StartPaused = s.StartPaused.Peek()
	c.NotifyComplete = s.NotifyComplete.Peek()
	c.NotifyError = s.NotifyError.Peek()
	c.CloseToTray = s.CloseToTray.Peek()
	c.AutoStart = s.AutoStart.Peek()
	c.ShowDetail = s.ShowDetail.Peek()
	return c
}

// addDirDefault is the newest folder that still exists, so adding a
// download again does not mean picking a folder every time.
func (a *App) addDirDefault() string {
	for _, dir := range a.cfg.RecentDirs {
		if st, err := os.Stat(dir); err == nil && st.IsDir() {
			return dir
		}
	}
	return a.cfg.DownloadDir
}

// addDirChoices lists the folders offered by the drop-down: the recent
// ones and the configured download folder.
func (a *App) addDirChoices() []string {
	dirs := normalizeRecentDirs(append(append([]string{}, a.cfg.RecentDirs...), a.cfg.DownloadDir))
	return dirs
}

// rememberAddDir puts the folder first among the recent ones, keeping the
// last few for the drop-down.
func (a *App) rememberAddDir(dir string) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return
	}
	c := a.configCopy()
	c.RecentDirs = normalizeRecentDirs(append([]string{dir}, c.RecentDirs...))
	a.setConfig(c)
	if a.cfgPath != "" {
		_ = c.Save(a.cfgPath)
	}
}

// OpenAdd opens the new-download dialog, prefilled with a link from the
// clipboard when there is one.
func (a *App) OpenAdd() {
	a.add = a.newAddForm()
	a.editGID = ""
	if mygo.App.IsReady() {
		a.add.URLs = clipboardURLs(mygo.Clipboard.ReadText())
	}
	a.loadAddSignals()
	a.setAddError("")
	a.addOpen.Set(true)
}

// clipboardURLs returns text when it is one or more links the dialog
// accepts, so a copied link is ready to download.
func clipboardURLs(text string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return ""
	}
	if _, err := parseURLs(text); err != nil {
		return ""
	}
	return text
}

// OpenAddWithURLs opens the dialog with URLs already filled in.
func (a *App) OpenAddWithURLs(text string) {
	a.add = a.newAddForm()
	a.add.URLs = strings.TrimSpace(text)
	a.editGID = ""
	a.loadAddSignals()
	a.setAddError("")
	a.addOpen.Set(true)
}

// CloseAdd closes the dialog.
func (a *App) CloseAdd() {
	a.addOpen.Set(false)
	a.addErr.Set("")
	a.editGID = ""
}

// OpenEdit fills the new-download form with a task's current settings, then
// adds it again with whatever the user changes.
func (a *App) OpenEdit(t *Task) {
	c := a.rpc()
	if c == nil {
		a.toastf("还没有连接 aria2")
		return
	}
	gid := t.GID
	snap := *t
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		opts, err := c.GetOption(ctx, gid)
		if err != nil {
			a.toastf("无法读取任务参数：%v", err)
			return
		}
		a.uiUpdate(func() {
			a.add = a.editAddForm(&snap, opts)
			a.editGID = gid
			a.addErr.Set("")
			a.loadAddSignals()
			a.addOpen.Set(true)
		})
	}()
}

// editAddForm is the new-download form filled from a task and its aria2
// options, so the dialog starts at what the task actually uses.
func (a *App) editAddForm(t *Task, opts map[string]string) AddForm {
	f := a.newAddForm()
	f.URLs = strings.Join(t.Sources, "\n")
	f.Mirror = len(t.Sources) > 1
	if t.Dir != "" {
		f.Dir = t.Dir
	}
	if v := strings.TrimSpace(opts["dir"]); v != "" {
		f.Dir = v
	}
	if v := strings.TrimSpace(opts["out"]); v != "" {
		f.Out = v
	} else {
		f.Out = t.Name
	}
	if n, err := strconv.Atoi(opts["split"]); err == nil && n > 0 {
		f.Split = n
	}
	if n, err := strconv.Atoi(opts["max-connection-per-server"]); err == nil && n > 0 {
		f.MaxConn = n
	}
	if n, err := strconv.ParseInt(opts["min-split-size"], 10, 64); err == nil && n > 0 {
		f.MinSplit = sizeValue(n)
	}
	if n, err := strconv.ParseInt(opts["max-download-limit"], 10, 64); err == nil && n > 0 {
		f.Speed = sizeValue(n)
	}
	f.Referer = opts["referer"]
	f.UserAgent = opts["user-agent"]
	f.Cookie = cookieHeader(opts["header"])
	f.Proxy = opts["all-proxy"]
	f.ProxyUser = opts["all-proxy-user"]
	f.ProxyPass = opts["all-proxy-passwd"]
	f.User = opts["http-user"]
	f.Pass = opts["http-passwd"]
	f.FTPUser = opts["ftp-user"]
	f.FTPPass = opts["ftp-passwd"]
	f.StartPaused = t.Status == "paused" || opts["pause"] == "true"
	f.Advanced = f.Referer != "" || f.Cookie != "" || f.UserAgent != "" ||
		f.Proxy != "" || f.ProxyUser != "" || f.User != "" || f.FTPUser != ""
	return f
}

// sizeValue renders bytes as the shortest aria2 size, such as 4M.
func sizeValue(n int64) string {
	for _, u := range []struct {
		unit   int64
		suffix string
	}{
		{1 << 30, "G"}, {1 << 20, "M"}, {1 << 10, "K"},
	} {
		if n >= u.unit && n%u.unit == 0 {
			return strconv.FormatInt(n/u.unit, 10) + u.suffix
		}
	}
	return strconv.FormatInt(n, 10)
}

// cookieHeader returns the Cookie line of aria2's header option.
func cookieHeader(h string) string {
	for _, line := range strings.Split(h, "\n") {
		line = strings.TrimSpace(line)
		if len(line) > 7 && strings.EqualFold(line[:7], "cookie:") {
			return strings.TrimSpace(line[7:])
		}
	}
	return ""
}

// SubmitAdd validates the form and starts the downloads.
func (a *App) SubmitAdd() {
	f := a.addFormFromSignals()
	a.add = f
	urls, err := parseURLs(f.URLs)
	if err != nil {
		a.setAddError(err.Error())
		return
	}
	if n, err := ParseSize(f.MinSplit); err != nil || n < MinSplitMin || n > MinSplitMax {
		a.setAddError("分段大小应在 1M–1024M 之间")
		return
	}
	editing := a.editGID
	skipped := 0
	if editing == "" {
		urls, skipped = a.dropKnownURLs(urls)
		if len(urls) == 0 {
			a.setAddError("这些链接已经在任务列表中")
			return
		}
		if !f.Mirror && len(urls) > 1 && strings.TrimSpace(f.Out) != "" {
			a.setAddError("多个链接分别下载时无法共用文件名，请清空文件名或勾选镜像合并")
			return
		}
	}
	if a.rpc() == nil {
		a.setAddError("还没有连接 aria2，请稍后再试")
		return
	}
	opts := a.addOptions(f, f.Mirror || len(urls) == 1)
	a.addOpen.Set(false)
	a.addErr.Set("")
	a.rememberAddDir(f.Dir)
	if editing != "" {
		a.editGID = ""
		// Resuming the same file needs the old name and no renaming.
		opts["continue"] = "true"
		opts["auto-file-renaming"] = "false"
		go a.editAndResume(editing, urls, opts)
		return
	}
	go a.addURLs(urls, f.Mirror, opts, skipped)
}

var editReleaseTimeout = 5 * time.Second

// editAndResume stops a task and adds it again with the settings just
// edited. aria2 fixes a download's options when it is added, so a new
// request is the only way to change them; the file and its .aria2 control
// file let it continue where it stopped.
func (a *App) editAndResume(gid string, urls []string, opts map[string]any) {
	c := a.rpc()
	if c == nil {
		a.toastf("还没有连接 aria2")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	st, statErr := c.TellStatus(ctx, gid)
	oldOpts, optErr := c.GetOption(ctx, gid)
	if statErr == nil && optErr != nil {
		a.toastf("无法读取任务参数：%v", optErr)
		return
	}
	oldStatus := ""
	var oldInfo aria2.Status
	removed := false
	var ctxErr error
	position := -1
	if statErr == nil {
		oldInfo = st
		oldStatus = st.Status
		if oldStatus == "waiting" || oldStatus == "paused" {
			if waiting, err := c.TellWaiting(ctx, 0, 1000); err == nil {
				for i, s := range waiting {
					if s.GID == gid {
						position = i
						break
					}
				}
			}
		}
		switch st.Status {
		case "active", "waiting", "paused":
			// Keep the link in history while the task is stopped, so a
			// crash before it is added again leaves something to retry.
			a.recordEditRecovery(gid, oldInfo, urls)
			if err := c.Remove(ctx, gid); err != nil {
				a.hist.Remove(gid)
				a.toastf("停止旧任务失败：%v", err)
				return
			}
			removed = true
			// The file must be free before the new request opens it.
			released := false
			deadline := time.Now().Add(editReleaseTimeout)
			for {
				st, err := c.TellStatus(ctx, gid)
				if err == nil && st.Status == "removed" {
					released = true
					break
				}
				if time.Now().After(deadline) {
					break
				}
				time.Sleep(100 * time.Millisecond)
			}
			if !released {
				ctxErr = fmt.Errorf("旧任务没有在 %s 内停止", editReleaseTimeout)
			}
		}
	}

	// A task may finish while its dialog is open. Then this becomes a
	// copy, like re-downloading a finished task: the old one stays.
	completed := statErr == nil && oldStatus == "complete"
	if completed {
		opts["continue"] = "false"
		opts["auto-file-renaming"] = "true"
	}

	var newGID string
	var err error
	if ctxErr != nil {
		err = ctxErr
	} else {
		newGID, err = c.AddURIAt(ctx, urls, opts, position)
	}
	if err != nil {
		if removed {
			// The old task is gone but its files remain: add it back with
			// what aria2 still knew about it, so a failed edit does not
			// leave the user without the download. Use a fresh context:
			// the original deadline may have been spent stopping the task.
			rctx, rcancel := context.WithTimeout(context.Background(), 15*time.Second)
			restore := restoreOptions(a.configCopy(), oldOpts, oldStatus)
			restoredGID, rerr := c.AddURIAt(rctx, urls, restore, position)
			if rerr != nil {
				rcancel()
				if statErr == nil {
					a.rememberLostTask(oldInfo, urls, err, rerr)
				}
				a.toastf("修改失败：%v；恢复原任务也失败：%v；原文件仍保留", err, rerr)
				a.RefreshNow()
			} else {
				_ = c.RemoveDownloadResult(rctx, gid)
				rcancel()
				a.hist.Remove(gid)
				a.uiUpdate(func() { a.reveal.Set(restoredGID) })
				a.toastf("修改失败：%v；已恢复原任务", err)
				a.RefreshNow()
			}
		} else {
			a.toastf("修改失败：%v", err)
		}
		return
	}
	if !completed {
		a.hist.Remove(gid)
		_ = c.RemoveDownloadResult(ctx, gid)
	}
	a.uiUpdate(func() { a.reveal.Set(newGID) })
	if completed {
		a.toastf("任务已完成，已按新设置下载副本")
	} else {
		a.toastf("已按新设置续传")
	}
	a.RefreshNow()
}

// restoreOptions rebuilds the options of a task that was removed for an
// edit, so it can be added back when the new options are rejected.
func restoreOptions(cfg Config, old map[string]string, status string) map[string]any {
	restored := retryOptions(cfg, &Task{
		Status: "error",
		Dir:    old["dir"],
		Name:   old["out"],
	})
	mergeRetryOptions(restored, old)
	restored["continue"] = "true"
	restored["auto-file-renaming"] = "false"
	if name := old["out"]; name != "" {
		restored["out"] = name
	}
	if status != "" {
		restored["pause"] = boolString(status == "paused")
	}
	return restored
}

// recordEditRecovery keeps a task's link in history while its edit stops
// it, so a crash before the new request leaves something to retry.
func (a *App) recordEditRecovery(gid string, st aria2.Status, urls []string) {
	now := time.Now()
	a.hist.Record(HistoryEntry{
		GID:          gid,
		Name:         st.Name(),
		Dir:          st.Dir,
		URIs:         urls,
		Total:        st.Total(),
		NumPieces:    st.PieceCount(),
		Bitfield:     st.Bitfield,
		Status:       "error",
		ErrorMessage: "修改下载参数时任务被中断，可重试恢复",
		AddedAt:      now,
		FinishedAt:   now,
	})
}

// rememberLostTask records a task whose edit and rollback both failed, so
// its link stays in the list as a failed task instead of disappearing.
func (a *App) rememberLostTask(st aria2.Status, urls []string, editErr, restoreErr error) {
	a.hist.Record(HistoryEntry{
		GID:          st.GID,
		Name:         st.Name(),
		Dir:          st.Dir,
		URIs:         urls,
		Total:        st.Total(),
		NumPieces:    st.PieceCount(),
		Bitfield:     st.Bitfield,
		Status:       "error",
		ErrorMessage: fmt.Sprintf("修改参数失败，未能恢复：%v；%v", editErr, restoreErr),
		AddedAt:      time.Now(),
		FinishedAt:   time.Now(),
	})
}

// dropKnownURLs removes links that are already queued, downloading or
// paused, and repeats within the batch, so one click does not add a
// download twice. Finished tasks are left alone: asking again is retrying.
func (a *App) dropKnownURLs(urls []string) (keep []string, skipped int) {
	known := make(map[string]bool, len(a.tasks))
	for _, t := range a.tasks {
		if t.Status == "complete" || t.Status == "error" || t.Status == "removed" {
			continue
		}
		for _, s := range t.Sources {
			known[normalizedURL(s)] = true
		}
	}
	seen := make(map[string]bool, len(urls))
	for _, u := range urls {
		key := normalizedURL(u)
		if known[key] || seen[key] {
			skipped++
			continue
		}
		seen[key] = true
		keep = append(keep, u)
	}
	return keep, skipped
}

// normalizedURL compares links as aria2 sees them: scheme and host are
// case-insensitive, the rest is not.
func normalizedURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return strings.TrimSpace(raw)
	}
	u.Scheme = strings.ToLower(u.Scheme)
	u.Host = strings.ToLower(u.Host)
	return u.String()
}

func (a *App) addOptions(f AddForm, single bool) map[string]any {
	minSplit := a.cfg.MinSplitBytes()
	if n, err := ParseSize(f.MinSplit); err == nil && n >= MinSplitMin && n <= MinSplitMax {
		minSplit = n
	}
	maxConn := f.MaxConn
	if maxConn <= 0 {
		maxConn = a.cfg.MaxConnPerSrv
	}
	maxConn = max(1, min(maxConn, 16))
	opts := map[string]any{
		"dir":                              strings.TrimSpace(f.Dir),
		"split":                            strconv.Itoa(max(1, min(f.Split, 64))),
		"max-connection-per-server":        strconv.Itoa(maxConn),
		"min-split-size":                   strconv.FormatInt(minSplit, 10),
		"continue":                         "true",
		"auto-file-renaming":               "true",
		"content-disposition-default-utf8": "true",
		"pause":                            boolString(f.StartPaused),
	}
	if single && strings.TrimSpace(f.Out) != "" {
		opts["out"] = strings.TrimSpace(f.Out)
	}
	if n, err := ParseSize(f.Speed); err == nil && n > 0 {
		opts["max-download-limit"] = strconv.FormatInt(n, 10)
	}
	if v := strings.TrimSpace(f.Referer); v != "" {
		opts["referer"] = v
	}
	if v := strings.TrimSpace(f.Cookie); v != "" {
		opts["header"] = []string{"Cookie: " + v}
	}
	if v := strings.TrimSpace(f.UserAgent); v != "" {
		opts["user-agent"] = v
	}
	if v := strings.TrimSpace(f.Proxy); v != "" {
		opts["all-proxy"] = v
	}
	if v := strings.TrimSpace(f.ProxyUser); v != "" {
		opts["all-proxy-user"] = v
		opts["all-proxy-passwd"] = f.ProxyPass
	}
	if v := strings.TrimSpace(f.User); v != "" {
		opts["http-user"] = v
		opts["http-passwd"] = f.Pass
	}
	if v := strings.TrimSpace(f.FTPUser); v != "" {
		opts["ftp-user"] = v
		opts["ftp-passwd"] = f.FTPPass
	}
	return opts
}

func (a *App) addURLs(urls []string, mirror bool, opts map[string]any, skipped int) {
	c := a.rpc()
	if c == nil {
		a.toastf("还没有连接 aria2")
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	added := 0
	failedCount := 0
	var failed []string
	if mirror {
		gid, err := c.AddURI(ctx, urls, opts)
		if err != nil {
			a.toastf("添加失败：%v", err)
			return
		}
		added = 1
		a.revealAfterAdd(gid)
	} else {
		for _, u := range urls {
			gid, err := c.AddURI(ctx, []string{u}, opts)
			if err != nil {
				failedCount++
				if len(failed) < 3 {
					failed = append(failed, shorten(u, 40)+"："+err.Error())
				}
				continue
			}
			if added == 0 {
				a.revealAfterAdd(gid)
			}
			added++
		}
	}
	if added == 0 && failedCount > 0 {
		a.toastf("添加失败（%d 个）：%s", failedCount, strings.Join(failed, "；"))
		return
	}
	switch {
	case failedCount > 0:
		a.toastf("已添加 %d 个任务，%d 个失败：%s", added, failedCount, strings.Join(failed, "；"))
	case skipped > 0:
		a.toastf("已添加 %d 个任务，跳过 %d 个重复链接", added, skipped)
	default:
		a.toastf("已添加 %d 个任务", added)
	}
	a.RefreshNow()
}

// revealAfterAdd marks a task to scroll to once the next poll lists it, so
// a task added while the list is scrolled away still comes into view.
func (a *App) revealAfterAdd(gid string) {
	if gid == "" {
		return
	}
	a.uiUpdate(func() { a.reveal.Set(gid) })
}

func parseURLs(text string) ([]string, error) {
	var urls []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "magnet:") || strings.HasSuffix(strings.Split(lower, "?")[0], ".torrent") {
			return nil, fmt.Errorf("当前版本不支持 BT / Magnet 任务：%s", shorten(line, 60))
		}
		u, err := url.Parse(line)
		if err != nil || u.Scheme == "" {
			return nil, fmt.Errorf("链接格式不正确：%s", shorten(line, 60))
		}
		switch strings.ToLower(u.Scheme) {
		case "http", "https", "ftp", "sftp":
		default:
			return nil, fmt.Errorf("不支持的协议 %q，请使用 HTTP、HTTPS、FTP 或 SFTP", u.Scheme)
		}
		if u.Host == "" {
			return nil, fmt.Errorf("链接缺少主机名：%s", shorten(line, 60))
		}
		urls = append(urls, line)
	}
	if len(urls) == 0 {
		return nil, fmt.Errorf("请至少输入一个下载链接")
	}
	return urls, nil
}

func (a *App) ChooseAddDir() {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:            a.win,
			Title:             "选择下载目录",
			DefaultPath:       a.add.Dir,
			Directory:         true,
			CreateDirectories: true,
		})
		if err != nil {
			a.toastf("无法打开目录选择器：%v", err)
			return
		}
		if len(paths) > 0 {
			a.uiUpdate(func() {
				a.add.Dir = paths[0]
				a.addS.Dir.Set(paths[0])
			})
		}
	}()
}

// PasteClipboard appends a URL from the clipboard to the dialog.
func (a *App) PasteClipboard() {
	text := strings.TrimSpace(mygo.Clipboard.ReadText())
	if text == "" {
		return
	}
	a.uiUpdate(func() {
		value := a.addS.URLs.Peek()
		if value != "" && !strings.HasSuffix(value, "\n") {
			value += "\n"
		}
		value += text
		a.add.URLs = value
		a.addS.URLs.Set(value)
	})
}

// ImportMetalink opens a file picker and adds a Metalink document.
func (a *App) ImportMetalink() {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent: a.win,
			Title:  "导入 Metalink",
			Filters: []mygo.FileFilter{
				{Name: "Metalink", Extensions: []string{"metalink", "meta4", "metalink4"}},
			},
		})
		if err != nil {
			a.toastf("无法打开文件选择器：%v", err)
			return
		}
		for _, p := range paths {
			a.addMetalinkFile(p)
		}
	}()
}

func (a *App) addMetalinkFile(path string) {
	c := a.rpc()
	if c == nil {
		a.toastf("还没有连接 aria2")
		return
	}
	f, err := os.Open(path)
	if err != nil {
		a.toastf("无法读取 Metalink：%v", err)
		return
	}
	defer f.Close()
	if st, err := f.Stat(); err == nil && st.Mode().IsRegular() && st.Size() > 8<<20 {
		a.toastf("Metalink 文件太大")
		return
	}
	data, err := io.ReadAll(io.LimitReader(f, 8<<20+1))
	if err != nil {
		a.toastf("无法读取 Metalink：%v", err)
		return
	}
	if len(data) > 8<<20 {
		a.toastf("Metalink 文件太大")
		return
	}
	if strings.Contains(strings.ToLower(string(data)), "magnet:") ||
		strings.Contains(strings.ToLower(string(data)), "application/x-bittorrent") {
		a.toastf("当前版本不支持包含 BT 资源的 Metalink")
		return
	}
	opts := map[string]any{
		"dir":                       a.cfg.DownloadDir,
		"continue":                  "true",
		"pause":                     boolString(a.cfg.StartPaused),
		"split":                     strconv.Itoa(max(1, min(a.cfg.Split, 64))),
		"max-connection-per-server": strconv.Itoa(max(1, min(a.cfg.MaxConnPerSrv, 16))),
		"min-split-size":            strconv.FormatInt(a.cfg.MinSplitBytes(), 10),
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		gids, err := c.AddMetalink(ctx, data, opts)
		if err != nil {
			a.toastf("导入 Metalink 失败：%v", err)
			return
		}
		a.toastf("已添加 %d 个任务", len(gids))
		if len(gids) > 0 {
			a.revealAfterAdd(gids[0])
		}
		a.RefreshNow()
	}()
}

// HandleDroppedFiles handles files dropped on the window.
func (a *App) HandleDroppedFiles(files []string) {
	for _, p := range files {
		ext := strings.ToLower(filepath.Ext(p))
		switch ext {
		case ".metalink", ".meta4", ".metalink4":
			a.addMetalinkFile(p)
		case ".torrent":
			a.toastf("当前版本不支持 BT 种子，请使用 HTTP/FTP 链接或 Metalink")
		case ".aria2":
			a.toastf("单独的 .aria2 是断点续传控制文件，不能直接添加；请重新添加原下载链接，并保留同目录的文件和 .aria2")
		case ".txt":
			if text := readURLFile(p); text != "" {
				a.OpenAddWithURLs(text)
			} else {
				a.toastf("文件里没有找到下载链接")
			}
		default:
			a.toastf("不支持的文件类型：%s", ext)
		}
	}
}

func readURLFile(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1<<20)
	total := 0
	var urls []string
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		total += len(line) + 1
		if total > 1<<20 {
			break
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") ||
			strings.HasPrefix(lower, "ftp://") || strings.HasPrefix(lower, "sftp://") {
			urls = append(urls, line)
		}
	}
	return strings.Join(urls, "\n")
}

// PauseSelected pauses the chosen tasks.
// quickToggle pauses or resumes one task from its row.
func (a *App) quickToggle(t *Task) {
	gid := t.GID
	if t.Status == "paused" {
		a.runCmd("已继续", func(ctx context.Context, c *aria2.Client) error {
			return c.Unpause(ctx, gid)
		})
		return
	}
	a.runCmd("已暂停", func(ctx context.Context, c *aria2.Client) error {
		return c.Pause(ctx, gid)
	})
}

func (a *App) PauseSelected() {
	tasks := a.selectedTasks()
	if len(tasks) == 0 {
		return
	}
	snaps := snapshotTasks(tasks)
	a.runCmd("", func(ctx context.Context, c *aria2.Client) error {
		for i := range snaps {
			t := &snaps[i]
			if t.History || (t.Status != "active" && t.Status != "waiting") {
				continue
			}
			if err := c.Pause(ctx, t.GID); err != nil {
				return err
			}
		}
		return nil
	})
}

// ResumeSelected resumes the chosen tasks.
func (a *App) ResumeSelected() {
	tasks := a.selectedTasks()
	if len(tasks) == 0 {
		return
	}
	snaps := snapshotTasks(tasks)
	a.runCmd("", func(ctx context.Context, c *aria2.Client) error {
		for i := range snaps {
			t := &snaps[i]
			if t.Status != "paused" {
				continue
			}
			if err := c.Unpause(ctx, t.GID); err != nil {
				return err
			}
		}
		return nil
	})
}

// RemoveSelected asks, then removes the chosen tasks.
func (a *App) RemoveSelected() {
	tasks := a.selectedTasks()
	if len(tasks) == 0 {
		return
	}
	title := "移除任务"
	body := "确定要移除选中的任务吗？已下载的文件默认保留。"
	if len(tasks) == 1 {
		body = fmt.Sprintf("确定要移除「%s」吗？已下载的文件默认保留。", shorten(tasks[0].Name, 60))
	}
	a.confirmShowFiles = true
	a.confirmRemoveFiles.Set(false)
	a.Confirm(title, body, true, func() { a.removeTasks(tasks, a.confirmRemoveFiles.Peek()) })
}

func (a *App) removeTasks(tasks []*Task, removeFiles bool) {
	snaps := snapshotTasks(tasks)
	a.runCmd("", func(ctx context.Context, c *aria2.Client) error {
		removed := make([]bool, len(snaps))
		var failed []string
		failedCount := 0
		for i := range snaps {
			t := &snaps[i]
			if t.History || t.Status == "complete" || t.Status == "error" {
				if err := c.RemoveDownloadResult(ctx, t.GID); err != nil && !aria2.IsNotFound(err) {
					failedCount++
					if len(failed) < 3 {
						failed = append(failed, shorten(t.Name, 30)+"："+err.Error())
					}
					continue
				}
				a.hist.Remove(t.GID)
				removed[i] = true
				continue
			}
			if err := c.Remove(ctx, t.GID); err != nil {
				failedCount++
				if len(failed) < 3 {
					failed = append(failed, shorten(t.Name, 30)+"："+err.Error())
				}
				continue
			}
			removed[i] = true
		}
		var removedSnaps []Task
		for i := range snaps {
			if removed[i] {
				removedSnaps = append(removedSnaps, snaps[i])
			}
		}
		if len(removedSnaps) > 0 {
			a.uiUpdate(func() {
				for i := range removedSnaps {
					t := &removedSnaps[i]
					if t.GID == a.selected.Peek() {
						a.selected.Set("")
					}
					if t.History {
						delete(a.byGID, t.GID)
					}
					a.sel.Delete(t.GID)
				}
			})
		}
		var fileFailed []string
		if removeFiles {
			time.Sleep(200 * time.Millisecond)
			for i := range snaps {
				if !removed[i] {
					continue
				}
				if err := deleteTaskFiles(&snaps[i]); err != nil && len(fileFailed) < 3 {
					fileFailed = append(fileFailed, err.Error())
				}
			}
		}
		removedCount := 0
		for _, ok := range removed {
			if ok {
				removedCount++
			}
		}
		switch {
		case failedCount > 0:
			a.toastf("已移除 %d 个任务，%d 个失败：%s", removedCount, failedCount, strings.Join(failed, "；"))
		case removeFiles && len(fileFailed) > 0:
			a.toastf("任务已移除，但部分文件删除失败：%s", strings.Join(fileFailed, "；"))
		case removeFiles:
			a.toastf("任务和文件已移除")
		default:
			a.toastf("任务已移除")
		}
		return nil
	})
}

// RetrySelected queues failed or finished tasks again. aria2 cannot
// restart a stopped download in place, so the old record is dropped once
// the new one is accepted, and a failed single-file task resumes its
// partial file instead of starting a second copy.
func (a *App) RetrySelected() {
	tasks := a.selectedTasks()
	if len(tasks) == 0 {
		return
	}
	c := a.rpc()
	if c == nil {
		a.toastf("还没有连接 aria2")
		return
	}
	cfg := a.configCopy()
	snaps := snapshotTasks(tasks)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		added := 0
		completed := 0
		failedCount := 0
		first := ""
		var failed []string
		for i := range snaps {
			t := &snaps[i]
			if len(t.Sources) == 0 {
				continue
			}
			if t.Status != "error" && t.Status != "complete" {
				continue
			}
			old, err := c.GetOption(ctx, t.GID)
			if err != nil {
				// A task kept only in the local history has no options
				// left to copy.
				old = nil
			}
			o := retryOptions(cfg, t)
			mergeRetryOptions(o, old)
			gid, err := c.AddURI(ctx, t.Sources, o)
			if err != nil {
				failedCount++
				if len(failed) < 3 {
					failed = append(failed, shorten(t.Name, 30)+"："+err.Error())
				}
				continue
			}
			// A failed task is replaced by its retry, so the list keeps
			// one entry. A finished task stays: its copy is an extra
			// download, not a replacement.
			if t.Status == "error" {
				a.hist.Remove(t.GID)
				_ = c.RemoveDownloadResult(ctx, t.GID)
			}
			if added == 0 {
				first = gid
			}
			if t.Status == "complete" {
				completed++
			}
			added++
		}
		if added == 0 {
			if failedCount > 0 {
				a.toastf("重试失败（%d 个）：%s", failedCount, strings.Join(failed, "；"))
			} else {
				a.toastf("没有可重试的任务")
			}
			return
		}
		a.uiUpdate(func() { a.reveal.Set(first) })
		if failedCount > 0 {
			a.toastf("已重新排队 %d 个任务，%d 个失败：%s", added, failedCount, strings.Join(failed, "；"))
		} else if completed > 0 {
			a.toastf("已重新排队 %d 个任务，完成任务的旧任务和文件保留", added)
		} else {
			a.toastf("已重新排队 %d 个任务", added)
		}
		a.RefreshNow()
	}()
}

// retryOptions are the options for adding a stopped task again.
func retryOptions(cfg Config, t *Task) map[string]any {
	dir := t.Dir
	if dir == "" {
		dir = cfg.DownloadDir
	}
	opts := map[string]any{
		"dir":                       dir,
		"continue":                  "true",
		"split":                     strconv.Itoa(max(1, min(cfg.Split, 64))),
		"max-connection-per-server": strconv.Itoa(max(1, min(cfg.MaxConnPerSrv, 16))),
		"min-split-size":            strconv.FormatInt(cfg.MinSplitBytes(), 10),
		"pause":                     boolString(cfg.StartPaused),
		"auto-file-renaming":        "true",
	}
	// A failed single-file task keeps its name, so aria2 picks up the
	// .aria2 control file and resumes rather than writing a second file.
	// A finished one keeps its name too, but starts over as a copy
	// (name.1, name.2, ...) instead of seeing the old file as complete.
	if len(t.Files) <= 1 && t.Name != "" {
		opts["out"] = t.Name
	}
	if t.Status == "error" {
		opts["auto-file-renaming"] = "false"
	} else if t.Status == "complete" {
		opts["continue"] = "false"
	}
	return opts
}

// retryCopyKeys are the per-task options a retry keeps from the stopped
// download: credentials, proxy, headers and connection tuning.
var retryCopyKeys = []string{
	"referer",
	"user-agent",
	"http-user",
	"http-passwd",
	"ftp-user",
	"ftp-passwd",
	"all-proxy",
	"all-proxy-user",
	"all-proxy-passwd",
	"split",
	"max-connection-per-server",
	"min-split-size",
}

// mergeRetryOptions copies what aria2 still knows about the stopped task
// into the options for adding it again, so a retry does not lose its
// authentication, proxy or request headers.
func mergeRetryOptions(opts map[string]any, old map[string]string) {
	for _, k := range retryCopyKeys {
		if v := strings.TrimSpace(old[k]); v != "" {
			opts[k] = v
		}
	}
	if h := old["header"]; strings.TrimSpace(h) != "" {
		var lines []string
		for _, line := range strings.Split(h, "\n") {
			if s := strings.TrimSpace(line); s != "" {
				lines = append(lines, s)
			}
		}
		if len(lines) > 0 {
			opts["header"] = lines
		}
	}
}

// MoveSelected moves a waiting task up or down in the queue.
func (a *App) MoveSelected(delta int) {
	tasks := a.selectedTasks()
	if len(tasks) != 1 {
		return
	}
	gid := tasks[0].GID
	a.runCmd("", func(ctx context.Context, c *aria2.Client) error {
		return c.ChangePosition(ctx, gid, delta, "POS_CUR")
	})
}

// PauseAll pauses every task.
func (a *App) PauseAll() {
	a.runCmd("已全部暂停", func(ctx context.Context, c *aria2.Client) error { return c.PauseAll(ctx) })
}

// ResumeAll resumes every task.
func (a *App) ResumeAll() {
	a.runCmd("已全部开始", func(ctx context.Context, c *aria2.Client) error { return c.UnpauseAll(ctx) })
}

// TogglePauseAll pauses when anything is active, else resumes.
func (a *App) TogglePauseAll() {
	if _, active, waiting, paused, _, _ := a.counts(); active > 0 || waiting > 0 {
		a.PauseAll()
	} else if paused > 0 {
		a.ResumeAll()
	}
}

// ClearFinished asks, then removes finished records.
func (a *App) ClearFinished() {
	a.confirmShowFiles = false
	a.Confirm("清除已完成记录", "将清除列表里的完成、失败记录和 aria2 的下载结果，已下载的文件不会被删除。", true, func() {
		c := a.rpc()
		if c == nil {
			a.toastf("还没有连接 aria2")
			return
		}
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			if err := c.PurgeDownloadResult(ctx); err != nil {
				a.toastf("清除记录失败：%v", err)
				return
			}
			a.hist.Clear()
			a.uiUpdate(func() {
				a.recorded = map[string]bool{}
				a.sel.Clear()
				a.selected.Set("")
			})
			a.toastf("已清除记录")
			a.RefreshNow()
		}()
	})
}

// OpenSelected opens the downloaded file or its folder.
func (a *App) OpenSelected() {
	tasks := a.selectedTasks()
	if len(tasks) == 0 {
		return
	}
	t := tasks[0]
	target := t.PrimaryFile()
	if t.Status == "complete" && target != "" {
		if _, err := os.Stat(target); err == nil {
			if err := mygo.Shell.OpenPath(target); err != nil {
				a.toastf("无法打开文件：%v", err)
			}
			return
		}
	}
	if target != "" {
		mygo.Shell.ShowItemInFolder(target)
		return
	}
	if t.Dir != "" {
		_ = mygo.Shell.OpenPath(t.Dir)
	}
}

// ShowInFolder reveals the selected download in the file manager.
func (a *App) ShowInFolder() {
	tasks := a.selectedTasks()
	if len(tasks) == 0 {
		return
	}
	t := tasks[0]
	if target := t.PrimaryFile(); target != "" {
		mygo.Shell.ShowItemInFolder(target)
		return
	}
	if t.Dir != "" {
		_ = mygo.Shell.OpenPath(t.Dir)
	}
}

// CopySelected copies the selected tasks' links.
func (a *App) CopySelected() {
	tasks := a.selectedTasks()
	var lines []string
	for _, t := range tasks {
		lines = append(lines, t.Sources...)
	}
	if len(lines) == 0 {
		return
	}
	mygo.Clipboard.WriteText(strings.Join(lines, "\n"))
	a.toastf("已复制 %d 个链接", len(lines))
}

// CopyPath copies the selected task's save path.
func (a *App) CopyPath() {
	tasks := a.selectedTasks()
	if len(tasks) == 0 {
		return
	}
	t := tasks[0]
	path := t.PrimaryFile()
	if path == "" {
		path = t.Dir
	}
	if path == "" {
		return
	}
	mygo.Clipboard.WriteText(path)
	a.toastf("已复制保存路径")
}

func (a *App) runCmd(success string, fn func(context.Context, *aria2.Client) error) {
	c := a.rpc()
	if c == nil {
		a.toastf("还没有连接 aria2")
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if err := fn(ctx, c); err != nil {
			a.toastf("操作失败：%v", err)
			a.RefreshNow()
			return
		}
		if success != "" {
			a.toastf("%s", success)
		}
		a.RefreshNow()
	}()
}

// Confirm opens the in-app confirmation dialog.
func (a *App) Confirm(title, body string, danger bool, action func()) {
	a.confirmTitle = title
	a.confirmBody = body
	a.confirmDanger = danger
	a.confirmAction = action
	a.confirmOpen.Set(true)
}

// CloseConfirm dismisses the dialog.
func (a *App) CloseConfirm() { a.confirmOpen.Set(false) }

// ConfirmAction runs the pending action and closes the dialog.
func (a *App) ConfirmAction() {
	fn := a.confirmAction
	a.confirmOpen.Set(false)
	a.confirmAction = nil
	if fn != nil {
		fn()
	}
}

// OpenSettings opens the settings dialog.
func (a *App) OpenSettings() {
	a.settings = a.configCopy()
	a.settings.ShowDetail = a.showPane
	a.loadSettingsSignals()
	a.settingsTab.Set("general")
	a.settingsMsg.Set("")
	a.settingsErr.Set(false)
	a.settingsBusy.Set(false)
	a.settingsOpen.Set(true)
}

// CloseSettings closes the settings dialog.
func (a *App) CloseSettings() { a.settingsOpen.Set(false) }

// SaveSettings validates and applies the settings.
func (a *App) SaveSettings() {
	if a.settingsBusy.Peek() {
		return
	}
	a.settings = a.settingsFromSignals()
	c := a.settings
	// A pasted secret often carries a trailing newline from the copy.
	c.Secret = strings.TrimSpace(c.Secret)
	c.Aria2Conf = strings.TrimSpace(c.Aria2Conf)
	if err := c.Validate(); err != nil {
		a.settingsErr.Set(true)
		a.settingsMsg.Set(err.Error())
		return
	}
	old := a.configCopy()
	needRestart := c.Port != old.Port || c.Secret != old.Secret || c.Mode != old.Mode || c.Aria2 != old.Aria2 || c.Aria2Conf != old.Aria2Conf
	if err := a.saveConfig(c); err != nil {
		a.settingsErr.Set(true)
		a.settingsMsg.Set("保存失败：" + err.Error())
		return
	}
	a.applyThemeSource()
	if c.Theme != old.Theme {
		a.applyTheme()
		a.bumpTheme()
	}
	_ = mygo.App.SetOpenAtLogin(c.AutoStart)

	// Keep the dialog open and say what is happening; the settings only
	// count once aria2 took them.
	if !needRestart {
		if cl := a.rpc(); cl != nil {
			a.settingsBusy.Set(true)
			a.settingsErr.Set(false)
			a.settingsMsg.Set("正在应用设置…")
			opts := c.GlobalOptions()
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()
				err := cl.ChangeGlobalOption(ctx, opts)
				if err != nil && aria2.IsRPCError(err) {
					// Older aria2 may reject per-download defaults in
					// changeGlobalOption; apply the common set instead.
					err = cl.ChangeGlobalOption(ctx, c.BasicGlobalOptions())
				}
				a.uiUpdate(func() {
					a.settingsBusy.Set(false)
					if err != nil {
						a.settingsErr.Set(true)
						a.settingsMsg.Set("设置已保存，但应用到 aria2 失败：" + err.Error())
						a.toastf("设置已保存，但应用失败：%v", err)
						return
					}
					a.settingsOpen.Set(false)
					a.settingsErr.Set(false)
					a.settingsMsg.Set("")
					a.toastf("设置已保存并已生效")
				})
			}()
			return
		}
	}

	a.settingsOpen.Set(false)
	a.settingsErr.Set(false)
	a.settingsMsg.Set("")
	if needRestart {
		a.RestartConnection()
		a.toastf("设置已保存，正在重新连接 aria2")
	} else {
		a.toastf("设置已保存，连接 aria2 后生效")
	}
}

// markTrayHint records that the app explained where the window went, once.
func (a *App) markTrayHint() bool {
	cfg := a.configCopy()
	if cfg.TrayHintShown {
		return false
	}
	cfg.TrayHintShown = true
	a.setConfig(cfg)
	if a.cfgPath != "" {
		_ = cfg.Save(a.cfgPath)
	}
	return true
}

// HiddenToTray explains the first time the window only hides to the tray,
// so closing it does not look like the app quit.
func (a *App) HiddenToTray() {
	if !a.markTrayHint() {
		return
	}
	n := mygo.NewNotification(mygo.NotificationOptions{
		ID:    "ariago-tray-hint",
		Group: "ariago",
		Title: "AriaGo 仍在运行",
		Body:  "已最小化到系统托盘，点击托盘图标可以恢复窗口。",
	})
	go func() { _ = n.Show() }()
}

// RestoreDefaultSettings resets the settings form to the defaults, keeping
// the connection identity and folders so saving does not move data or
// change how aria2 is reached.
func (a *App) RestoreDefaultSettings() {
	s := a.settings
	def := DefaultConfig(s.DataDir, s.DownloadDir, filepath.Dir(s.LogFile))
	def.Mode, def.Port, def.Secret, def.Aria2, def.Aria2Conf = s.Mode, s.Port, s.Secret, s.Aria2, s.Aria2Conf
	def.DataDir, def.DownloadDir = s.DataDir, s.DownloadDir
	def.SessionFile, def.LogFile, def.HistoryFile = s.SessionFile, s.LogFile, s.HistoryFile
	def.RecentDirs = s.RecentDirs
	a.settings = def
	a.loadSettingsSignals()
	a.settingsErr.Set(false)
	a.settingsMsg.Set("已恢复默认设置，保存后生效")
}

func (a *App) saveConfig(c Config) error {
	c.SplitPercent = a.splitPct.Peek()
	a.setConfig(c)
	a.showPane = c.ShowDetail
	if a.hist != nil {
		a.hist.SetLimit(c.HistoryLimit)
	}
	a.bump()
	return c.Save(a.cfgPath)
}

// RestartConnection reconnects with the current configuration, stopping a
// daemon this app started when the connection settings changed.
func (a *App) RestartConnection() {
	if a.cancel != nil {
		a.cancel()
	}
	old := a.daemonHandle()
	a.setRPC(nil, nil, "")
	a.uiUpdate(func() {
		a.conn = ConnConnecting
		a.connErr = ""
	})
	a.ctx, a.cancel = context.WithCancel(context.Background())
	go func() {
		if old != nil && old.Owned() {
			old.Stop()
		}
		a.connectLoop(a.ctx)
	}()
}

// TestConnection tests the port and secret in the settings form.
func (a *App) TestConnection() {
	c := a.settingsFromSignals()
	a.settingsErr.Set(false)
	a.settingsMsg.Set("正在连接…")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel()
		cl := aria2.NewClient("127.0.0.1", c.Port, c.Secret)
		v, err := cl.Version(ctx)
		a.uiUpdate(func() {
			if err != nil {
				a.settingsErr.Set(true)
				a.settingsMsg.Set("连接失败：" + err.Error())
				return
			}
			a.settingsMsg.Set("连接成功 · aria2 " + v.Version)
		})
	}()
}

// ChooseSettingsDir picks the download directory in settings.
func (a *App) ChooseSettingsDir() {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:            a.win,
			Title:             "选择下载目录",
			DefaultPath:       a.settings.DownloadDir,
			Directory:         true,
			CreateDirectories: true,
		})
		if err != nil {
			a.toastf("无法打开目录选择器：%v", err)
			return
		}
		if len(paths) > 0 {
			a.uiUpdate(func() {
				a.settings.DownloadDir = paths[0]
				a.settingsS.DownloadDir.Set(paths[0])
			})
		}
	}()
}

// ChooseAria2Conf picks an aria2.conf file for the managed daemon.
func (a *App) ChooseAria2Conf() {
	current := strings.TrimSpace(a.settings.Aria2Conf)
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:      a.win,
			Title:       "选择 aria2.conf",
			DefaultPath: current,
		})
		if err != nil {
			a.toastf("无法打开文件选择器：%v", err)
			return
		}
		if len(paths) > 0 {
			path := paths[0]
			a.uiUpdate(func() {
				a.settings.Aria2Conf = path
				a.settingsS.Aria2Conf.Set(path)
			})
		}
	}()
}

// OpenDataDir opens the configuration directory.
func (a *App) OpenDataDir() {
	if err := mygo.Shell.OpenPath(a.cfg.DataDir); err != nil {
		a.toastf("无法打开目录：%v", err)
	}
}

// OpenLog opens aria2's log file.
func (a *App) OpenLog() {
	if _, err := os.Stat(a.cfg.LogFile); err != nil {
		a.toastf("日志文件还没有生成")
		return
	}
	if err := mygo.Shell.OpenPath(a.cfg.LogFile); err != nil {
		a.toastf("无法打开日志：%v", err)
	}
}

// Restart relaunches the app, applying connection changes.
func (a *App) Restart() {
	mygo.App.Relaunch()
}

// ShouldHideOnClose reports whether closing the window should hide it to the
// tray instead of quitting.
func (a *App) ShouldHideOnClose() bool {
	return a.cfg.CloseToTray && a.tray != nil
}

// ShowDetail reports whether the detail pane is shown.
func (a *App) ShowDetail() bool { return a.showPane }

// SetShowDetail shows or hides the detail pane.
func (a *App) SetShowDetail(v bool) {
	a.showPane = v
	cfg := a.configCopy()
	cfg.ShowDetail = v
	a.setConfig(cfg)
	a.bump()
}

// SaveState writes the configuration and history.
func (a *App) SaveState() {
	cfg := a.configCopy()
	cfg.ShowDetail = a.showPane
	cfg.SplitPercent = a.splitPct.Peek()
	a.setConfig(cfg)
	_ = cfg.Save(a.cfgPath)
	a.hist.Save()
}

// ShowMain brings the main window forward.
func (a *App) ShowMain() {
	if a.win == nil {
		return
	}
	a.win.Show()
	a.win.Focus()
}

// ShowAbout shows the about dialog.
func (a *App) ShowAbout() {
	go func() {
		_, _ = mygo.Dialog.Message(mygo.MessageOptions{
			Parent:  a.win,
			Type:    mygo.MessageInfo,
			Title:   "AriaGo",
			Message: "AriaGo " + mygo.App.Version(),
			Detail:  "一个清新、原生、专注本机的 aria2 下载管理器。\n\n" + aria2Label(a.rpcVersion()) + "\n基于 mygo 构建",
			Buttons: []string{"好"},
		})
	}()
}

// localPath turns a file:// URI from a desktop entry into a local path.
func localPath(arg string) string {
	if !strings.HasPrefix(strings.ToLower(arg), "file://") {
		return arg
	}
	u, err := url.Parse(arg)
	if err != nil {
		return arg
	}
	p, err := url.PathUnescape(u.Path)
	if err != nil {
		p = u.Path
	}
	if u.Host != "" && !strings.EqualFold(u.Host, "localhost") {
		p = "//" + u.Host + p
	}
	if len(p) >= 3 && p[0] == '/' && p[2] == ':' {
		p = p[1:]
	}
	return filepath.FromSlash(p)
}

// HandleSecondInstance opens files or URLs passed to a second launch.
func (a *App) HandleSecondInstance(args []string) {
	a.ShowMain()
	for _, arg := range args {
		arg = localPath(arg)
		lower := strings.ToLower(arg)
		switch {
		case strings.HasSuffix(lower, ".metalink"), strings.HasSuffix(lower, ".meta4"), strings.HasSuffix(lower, ".metalink4"):
			a.addMetalinkFile(arg)
		case strings.HasSuffix(lower, ".torrent"), strings.HasPrefix(lower, "magnet:"):
			a.toastf("当前版本不支持 BT 种子")
		case strings.HasPrefix(lower, "http://"), strings.HasPrefix(lower, "https://"),
			strings.HasPrefix(lower, "ftp://"), strings.HasPrefix(lower, "sftp://"):
			a.uiUpdate(func() { a.OpenAddWithURLs(arg) })
		}
	}
}

// HandleOpenFile handles a file the app was asked to open.
func (a *App) HandleOpenFile(path string) {
	path = localPath(path)
	lower := strings.ToLower(path)
	switch {
	case strings.HasSuffix(lower, ".metalink"), strings.HasSuffix(lower, ".meta4"), strings.HasSuffix(lower, ".metalink4"):
		a.addMetalinkFile(path)
	case strings.HasSuffix(lower, ".torrent"):
		a.toastf("当前版本不支持 BT 种子")
	case strings.HasSuffix(lower, ".aria2"):
		a.toastf("单独的 .aria2 是断点续传控制文件，不能直接添加；请重新添加原下载链接，并保留同目录的文件和 .aria2")
	case strings.HasSuffix(lower, ".txt"):
		if text := readURLFile(path); text != "" {
			a.uiUpdate(func() { a.OpenAddWithURLs(text) })
		}
	}
}

// ApplyThemeSource tells the system which appearance the app wants.
func (a *App) ApplyThemeSource() { a.applyThemeSource() }

func (a *App) applyThemeSource() {
	switch a.cfg.Theme {
	case ThemeLight:
		mygo.Theme.SetSource(mygo.ThemeLight)
	case ThemeDark:
		mygo.Theme.SetSource(mygo.ThemeDark)
	default:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
}

func snapshotTasks(tasks []*Task) []Task {
	out := make([]Task, len(tasks))
	for i, t := range tasks {
		if t != nil {
			out[i] = *t
		}
	}
	return out
}

// deleteTaskFiles removes a removed task's files and aria2 control files,
// staying inside the task's download directory.
func deleteTaskFiles(t *Task) error {
	if t.Dir == "" {
		return nil
	}
	var paths []string
	for _, f := range t.Files {
		if f.Path != "" {
			paths = append(paths, f.Path)
		}
	}
	if len(paths) == 0 {
		if p := t.PrimaryFile(); p != "" {
			paths = append(paths, p)
		}
	}
	var firstErr error
	for _, raw := range paths {
		p := filepath.Clean(raw)
		if !insideDir(t.Dir, p) {
			continue
		}
		for _, path := range []string{p, p + ".aria2"} {
			if !insideDir(t.Dir, path) {
				continue
			}
			var err error
			for attempt := 0; attempt < 3; attempt++ {
				err = os.Remove(path)
				if err == nil || os.IsNotExist(err) {
					break
				}
				time.Sleep(150 * time.Millisecond)
			}
			if err != nil && !os.IsNotExist(err) && firstErr == nil {
				firstErr = fmt.Errorf("%s：%w", filepath.Base(path), err)
			}
		}
	}
	return firstErr
}

func insideDir(dir, path string) bool {
	dir = filepath.Clean(dir)
	path = filepath.Clean(path)
	rel, err := filepath.Rel(dir, path)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return false
	}
	realDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return false
	}
	realPath, err := filepath.EvalSymlinks(path)
	if err != nil {
		parent, perr := filepath.EvalSymlinks(filepath.Dir(path))
		if perr != nil {
			return false
		}
		realPath = filepath.Join(parent, filepath.Base(path))
	}
	rel, err = filepath.Rel(realDir, realPath)
	return err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator))
}

func shorten(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

func (a *App) rpc() *aria2.Client {
	a.connMu.RLock()
	defer a.connMu.RUnlock()
	return a.client
}

func (a *App) rpcVersion() string {
	a.connMu.RLock()
	defer a.connMu.RUnlock()
	return a.version
}

func (a *App) rpcWithVersion() (*aria2.Client, string) {
	a.connMu.RLock()
	defer a.connMu.RUnlock()
	return a.client, a.version
}

func (a *App) daemonHandle() *aria2.Daemon {
	a.connMu.RLock()
	defer a.connMu.RUnlock()
	return a.daemon
}

func (a *App) setRPC(d *aria2.Daemon, c *aria2.Client, version string) {
	a.connMu.Lock()
	defer a.connMu.Unlock()
	a.daemon = d
	a.client = c
	a.version = version
}

func (a *App) setVersion(version string) {
	a.connMu.Lock()
	defer a.connMu.Unlock()
	a.version = version
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
