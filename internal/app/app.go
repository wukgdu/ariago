package app

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/wukgdu/ariago/internal/aria2"
)

// ConnState is the RPC connection state.
type ConnState int

const (
	ConnConnecting ConnState = iota
	ConnConnected
	ConnReconnecting
	ConnFailed
)

// Filter is the task list's tab.
type Filter int

const (
	FilterAll Filter = iota
	FilterDownloading
	FilterWaiting
	FilterPaused
	FilterComplete
	FilterFailed
)

// SortMode orders the task list.
type SortMode int

const (
	SortDefault SortMode = iota
	SortName
	SortSize
	SortProgress
	SortSpeed
)

// Task is one download, live or from history.
type Task struct {
	GID         string
	Name        string
	Status      string
	Total       int64
	Completed   int64
	Uploaded    int64
	DownSpeed   int64
	UpSpeed     int64
	Connections int
	Dir         string
	Sources     []string
	ErrorCode   int
	ErrorText   string
	Files       []aria2.File
	Bitfield    string
	NumPieces   int
	AddedAt     time.Time
	FinishedAt  time.Time
	History     bool
	Missing     bool
}

// Progress is 0..1.
func (t *Task) Progress() float64 {
	if t.Total <= 0 {
		return 0
	}
	if t.Status == "complete" {
		return 1
	}
	p := float64(t.Completed) / float64(t.Total)
	if p > 1 {
		p = 1
	}
	return p
}

// Remaining is the number of bytes left.
func (t *Task) Remaining() int64 {
	if t.Total <= t.Completed {
		return 0
	}
	return t.Total - t.Completed
}

// AverageSpeed is the download's total size over the time from when it was
// first seen to when it finished.
func (t *Task) AverageSpeed() int64 {
	if t.Total <= 0 || t.AddedAt.IsZero() || t.FinishedAt.IsZero() || !t.FinishedAt.After(t.AddedAt) {
		return 0
	}
	v := float64(t.Total) / t.FinishedAt.Sub(t.AddedAt).Seconds()
	if math.IsInf(v, 0) || math.IsNaN(v) || v >= float64(math.MaxInt64) {
		return math.MaxInt64
	}
	return int64(v)
}

// FinishedTime is the completion time in local time, or "—".
func (t *Task) FinishedTime() string {
	if t.FinishedAt.IsZero() {
		return "—"
	}
	return t.FinishedAt.Local().Format("2006-01-02 15:04")
}

// ETA is the estimated time left.
func (t *Task) ETA() string {
	if t.Status != "active" {
		return "—"
	}
	return FormatETA(t.Remaining(), t.DownSpeed)
}

// StatusLabel is the Chinese label of the aria2 status.
func (t *Task) StatusLabel() string {
	switch t.Status {
	case "active":
		return "下载中"
	case "waiting":
		return "等待中"
	case "paused":
		return "已暂停"
	case "complete":
		return "已完成"
	case "error":
		return "失败"
	case "removed":
		return "已移除"
	default:
		return t.Status
	}
}

// ErrorLabel is the Chinese explanation of the task's failure.
func (t *Task) ErrorLabel() string {
	if t.ErrorCode > 0 {
		return aria2.ErrorText(t.ErrorCode)
	}
	return t.ErrorText
}

// ErrorDetail names the failure with aria2's code, what it means, and the
// message aria2 gave, when it gave one.
func (t *Task) ErrorDetail() string {
	var parts []string
	label := aria2.ErrorText(t.ErrorCode)
	if t.ErrorCode > 0 {
		parts = append(parts, fmt.Sprintf("错误码 %d", t.ErrorCode))
		if label != "" && !strings.Contains(label, "错误码") {
			parts = append(parts, label)
		}
	}
	if msg := strings.TrimSpace(t.ErrorText); msg != "" {
		parts = append(parts, msg)
	}
	if len(parts) == 0 {
		return "下载失败"
	}
	return strings.Join(parts, " · ")
}

// Host is the first source's host.
func (t *Task) Host() string {
	for _, s := range t.Sources {
		if i := strings.Index(s, "://"); i > 0 {
			rest := s[i+3:]
			if j := strings.IndexAny(rest, "/?#"); j >= 0 {
				rest = rest[:j]
			}
			return rest
		}
	}
	return ""
}

// PrimaryFile is the first file's path.
func (t *Task) PrimaryFile() string {
	for _, f := range t.Files {
		if f.Path != "" {
			return f.Path
		}
	}
	if t.Dir != "" && t.Name != "" {
		return filepath.Join(t.Dir, t.Name)
	}
	return ""
}

// Snapshot is one poll's result.
// ChecksumState is the checksum panel's state for one task.
type ChecksumState struct {
	Algo      string
	Expected  string
	Computed  string
	Err       string
	Computing bool
	HasResult bool
	Compared  bool
	Match     bool
	Seq       int

	// AlgoSig and ExpectedSig are what the widgets edit; the fields above
	// stay what the checksum code works with.
	AlgoSig     *ui.Signal[string]
	ExpectedSig *ui.Signal[string]
}

type Snapshot struct {
	Tasks   []*Task
	Version string
}

// App is AriaGo's state and behavior.
type App struct {
	win     *mygo.Window
	cfg     Config
	cfgPath string
	cfgMu   sync.RWMutex
	connMu  sync.RWMutex
	daemon  *aria2.Daemon
	client  *aria2.Client
	version string
	ctx     context.Context
	cancel  context.CancelFunc
	hist    *History

	conn    ConnState
	connErr string

	tasks     []*Task
	byGID     map[string]*Task
	firstSeen map[string]time.Time
	speedHist map[string][]int64
	seen      map[string]string
	recorded  map[string]bool
	checks    map[string]*ChecksumState

	// rev wakes what the view shows of the app's plain state: the task
	// list, the connection, and the forms.
	rev         *ui.Signal[int]
	selected    *ui.Signal[string]
	sel         *ui.Set[string]
	reveal      *ui.Signal[string] // GID of a task to show after adding it
	listEl      *ui.ListElement[*Task, string]
	listScroll  *ui.ScrollState
	filter      *ui.Signal[int]
	query       *ui.Signal[string]
	searchEl    ui.Element
	sortLabel   *ui.Signal[string]
	sortDesc    *ui.Signal[bool]
	splitPct    *ui.Signal[float32]
	showPane    bool
	autoPicked  bool
	themeSeq    *ui.Signal[int]
	checksumRev *ui.Signal[int]

	addOpen      *ui.Signal[bool]
	add          AddForm
	addS         addSignals
	addErr       *ui.Signal[string]
	editGID      string // task being edited and resumed, not a new one
	settingsOpen *ui.Signal[bool]
	settingsTab  *ui.Signal[string]
	settings     Config
	settingsS    settingsSignals
	settingsMsg  *ui.Signal[string]
	settingsErr  *ui.Signal[bool]
	settingsBusy *ui.Signal[bool]

	confirmOpen        *ui.Signal[bool]
	confirmTitle       string
	confirmBody        string
	confirmAction      func()
	confirmDanger      bool
	confirmShowFiles   bool
	confirmRemoveFiles *ui.Signal[bool]

	toast    string
	toastSeq *ui.Signal[int]
	quitting bool
	tray     *mygo.Tray

	missingChecked map[string]bool
	refreshing     atomic.Bool
}

// New creates the app.
func New(cfg Config, cfgPath string) *App {
	a := &App{
		cfg:                cfg,
		cfgPath:            cfgPath,
		hist:               LoadHistory(cfg.HistoryFile, cfg.HistoryLimit),
		showPane:           cfg.ShowDetail,
		byGID:              map[string]*Task{},
		firstSeen:          map[string]time.Time{},
		speedHist:          map[string][]int64{},
		seen:               map[string]string{},
		recorded:           map[string]bool{},
		checks:             map[string]*ChecksumState{},
		missingChecked:     map[string]bool{},
		rev:                ui.NewSignal(0),
		selected:           ui.NewSignal(""),
		sel:                ui.NewSet[string](),
		reveal:             ui.NewSignal(""),
		listScroll:         ui.NewScrollState(),
		filter:             ui.NewSignal(int(FilterAll)),
		query:              ui.NewSignal(""),
		sortLabel:          ui.NewSignal(cfg.Sort),
		sortDesc:           ui.NewSignal(cfg.SortDesc),
		splitPct:           ui.NewSignal(cfg.SplitPercent),
		themeSeq:           ui.NewSignal(0),
		checksumRev:        ui.NewSignal(0),
		addOpen:            ui.NewSignal(false),
		addErr:             ui.NewSignal(""),
		settingsOpen:       ui.NewSignal(false),
		settingsTab:        ui.NewSignal("general"),
		settingsMsg:        ui.NewSignal(""),
		settingsErr:        ui.NewSignal(false),
		settingsBusy:       ui.NewSignal(false),
		confirmOpen:        ui.NewSignal(false),
		confirmRemoveFiles: ui.NewSignal(false),
		toastSeq:           ui.NewSignal(0),
	}
	a.add = a.newAddForm()
	a.settings = cfg
	a.loadAddSignals()
	a.loadSettingsSignals()
	a.ensureSelection()
	return a
}

// bump wakes the parts of the view that show the app's plain state.
func (a *App) bump() {
	a.rev.Set(a.rev.Peek() + 1)
}

func (a *App) bumpChecksums() {
	a.checksumRev.Set(a.checksumRev.Peek() + 1)
}

func (a *App) bumpTheme() {
	a.themeSeq.Set(a.themeSeq.Peek() + 1)
}

// Attach gives the app its window and starts connecting.
func (a *App) Attach(win *mygo.Window) {
	a.win = win
	a.ctx, a.cancel = context.WithCancel(context.Background())
	mygo.Theme.OnUpdated(func() {
		a.uiUpdate(func() {
			a.applyTheme()
			a.themeSeq.Set(a.themeSeq.Peek() + 1)
		})
	})
	go a.connectLoop(a.ctx)
}

// Win returns the main window.
func (a *App) Win() *mygo.Window { return a.win }

// Config returns a copy of the configuration.
func (a *App) Config() Config { return a.cfg }

// SetTray remembers the tray icon.
func (a *App) SetTray(t *mygo.Tray) { a.tray = t }

func (a *App) applyGlobalOptions(c *aria2.Client) {
	if c == nil {
		return
	}
	cfg := a.configCopy()
	opts := cfg.GlobalOptions()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := c.ChangeGlobalOption(ctx, opts); err != nil && aria2.IsRPCError(err) {
			_ = c.ChangeGlobalOption(ctx, cfg.BasicGlobalOptions())
		}
	}()
}

func (a *App) daemonConfig() aria2.DaemonConfig {
	a.cfgMu.RLock()
	defer a.cfgMu.RUnlock()
	_, port, secret := a.cfg.DaemonConfig()
	return aria2.DaemonConfig{
		Host:             "127.0.0.1",
		Port:             port,
		Secret:           secret,
		Aria2Path:        a.cfg.Aria2,
		Aria2Conf:        a.cfg.Aria2Conf,
		DownloadDir:      a.cfg.DownloadDir,
		SessionFile:      a.cfg.SessionFile,
		LogFile:          a.cfg.LogFile,
		MaxConcurrent:    a.cfg.MaxConcurrent,
		Split:            a.cfg.Split,
		MaxConnPerServer: a.cfg.MaxConnPerSrv,
		MinSplitSize:     a.cfg.MinSplitBytes(),
		FileAllocation:   a.cfg.FileAlloc,
		MaxTries:         a.cfg.MaxTries,
		Timeout:          a.cfg.Timeout,
		UserAgent:        a.cfg.UserAgent,
		Proxy:            a.cfg.Proxy,
		AttachOnly:       a.cfg.Mode == ModeAttach,
	}
}

func (a *App) configCopy() Config {
	a.cfgMu.RLock()
	defer a.cfgMu.RUnlock()
	return a.cfg
}

func (a *App) setConfig(c Config) {
	a.cfgMu.Lock()
	a.cfg = c
	a.cfgMu.Unlock()
}

func (a *App) connectLoop(ctx context.Context) {
	delay := time.Second
	for {
		if ctx.Err() != nil {
			return
		}
		d := aria2.NewDaemon(a.daemonConfig())
		err := d.Ensure(ctx)
		if err != nil {
			a.uiUpdate(func() {
				a.conn = ConnFailed
				a.connErr = err.Error()
			})
			if !sleep(ctx, delay) {
				return
			}
			if delay < 10*time.Second {
				delay *= 2
			}
			continue
		}
		a.setRPC(d, d.Client(), d.Version())
		a.applyGlobalOptions(d.Client())
		a.uiUpdate(func() {
			a.conn = ConnConnected
			a.connErr = ""
		})
		a.RefreshNow()
		a.pollLoop(ctx)
		return
	}
}

// How often the app polls aria2: quickly while something downloads, and
// slowly when the queue is idle, where only a state change can matter.
const (
	pollActiveInterval = 900 * time.Millisecond
	pollIdleInterval   = 3 * time.Second
)

// pollInterval is the wait before the poll that follows snap.
func pollInterval(snap Snapshot) time.Duration {
	for _, t := range snap.Tasks {
		if t.Status == "active" {
			return pollActiveInterval
		}
	}
	return pollIdleInterval
}

func (a *App) pollLoop(ctx context.Context) {
	timer := time.NewTimer(pollActiveInterval)
	defer timer.Stop()
	failures := 0
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		if a.rpc() == nil {
			timer.Reset(pollIdleInterval)
			continue
		}
		cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		snap, err := a.fetch(cctx)
		cancel()
		if err != nil {
			failures++
			a.uiUpdate(func() {
				if a.conn == ConnConnected {
					a.conn = ConnReconnecting
				}
				a.connErr = err.Error()
			})
			if failures >= 3 {
				// The process may have exited; stop the old handle so its
				// managed process does not become an orphan, then attach
				// or start again.
				if old := a.daemonHandle(); old != nil {
					old.Stop()
				}
				d := aria2.NewDaemon(a.daemonConfig())
				if err := d.Ensure(ctx); err == nil {
					a.setRPC(d, d.Client(), d.Version())
					failures = 0
					a.uiUpdate(func() {
						a.conn = ConnConnected
						a.connErr = ""
					})
				}
			}
			timer.Reset(pollActiveInterval)
			continue
		}
		failures = 0
		a.applyAsync(snap)
		timer.Reset(pollInterval(snap))
	}
}

func (a *App) fetch(ctx context.Context) (Snapshot, error) {
	var snap Snapshot
	c, version := a.rpcWithVersion()
	if c == nil {
		return snap, errors.New("尚未连接 aria2")
	}
	active, waiting, stopped, err := c.TellAll(ctx)
	if err != nil && !aria2.IsRPCError(err) {
		// Fall back for aria2 builds without JSON-RPC batches; an RPC
		// error, such as a wrong secret, would fail one by one too.
		active, err = c.TellActive(ctx)
		if err != nil {
			return snap, err
		}
		waiting, err = c.TellWaiting(ctx, 0, 200)
		if err != nil {
			return snap, err
		}
		stopped, err = c.TellStopped(ctx, 0, 100)
		if err != nil {
			return snap, err
		}
	}
	if err != nil {
		return snap, err
	}
	snap.Version = version
	seen := map[string]bool{}
	add := func(list []aria2.Status) {
		for _, s := range list {
			if s.GID == "" || seen[s.GID] || s.Status == "removed" {
				continue
			}
			seen[s.GID] = true
			snap.Tasks = append(snap.Tasks, taskFromStatus(s))
		}
	}
	add(active)
	add(waiting)
	add(stopped)
	return snap, nil
}

func taskFromStatus(s aria2.Status) *Task {
	t := &Task{
		GID:         s.GID,
		Name:        s.Name(),
		Status:      s.Status,
		Total:       s.Total(),
		Completed:   s.Completed(),
		Uploaded:    s.Uploaded(),
		DownSpeed:   s.Down(),
		UpSpeed:     s.Up(),
		Connections: s.ConnectionCount(),
		Dir:         s.Dir,
		Sources:     s.Sources(),
		ErrorCode:   s.Error(),
		ErrorText:   s.ErrorMessage,
		Files:       s.Files,
		Bitfield:    s.Bitfield,
		NumPieces:   s.PieceCount(),
	}
	// aria2's speeds are a short window and outlive a stopped download;
	// a task that is not running has no live rate.
	if t.Status != "active" {
		t.DownSpeed, t.UpSpeed, t.Connections = 0, 0, 0
	}
	return t
}

func (a *App) applyAsync(snap Snapshot) {
	a.uiUpdate(func() {
		if a.conn != ConnConnected {
			a.conn = ConnConnected
			a.connErr = ""
		}
		a.apply(snap)
	})
}

func (a *App) apply(snap Snapshot) {
	if snap.Version != "" {
		a.setVersion(snap.Version)
	}
	now := time.Now()
	entries := a.hist.Entries()
	hist := make(map[string]HistoryEntry, len(entries))
	for _, e := range entries {
		hist[e.GID] = e
	}
	tasks := make([]*Task, 0, len(snap.Tasks)+16)
	byGID := make(map[string]*Task, len(snap.Tasks))
	for _, t := range snap.Tasks {
		if t.Status == "complete" || t.Status == "error" {
			switch {
			case !t.FinishedAt.IsZero():
			case a.byGID[t.GID] != nil && !a.byGID[t.GID].FinishedAt.IsZero():
				t.FinishedAt = a.byGID[t.GID].FinishedAt
			case !hist[t.GID].FinishedAt.IsZero():
				t.FinishedAt = hist[t.GID].FinishedAt
			default:
				t.FinishedAt = now
			}
		}
		if t.AddedAt.IsZero() {
			switch {
			case !a.firstSeen[t.GID].IsZero():
				t.AddedAt = a.firstSeen[t.GID]
			case !hist[t.GID].AddedAt.IsZero():
				t.AddedAt = hist[t.GID].AddedAt
			default:
				a.firstSeen[t.GID] = now
				t.AddedAt = now
			}
		}
		if prev := a.byGID[t.GID]; prev != nil {
			if prev.Missing {
				t.Missing = true
			}
			*prev = *t
			t = prev
		}
		tasks = append(tasks, t)
		byGID[t.GID] = t
	}
	for _, e := range entries {
		if _, ok := byGID[e.GID]; ok {
			continue
		}
		t := &Task{
			GID:        e.GID,
			Name:       e.Name,
			Status:     e.Status,
			Total:      e.Total,
			Completed:  e.Total,
			Dir:        e.Dir,
			NumPieces:  e.NumPieces,
			Bitfield:   e.Bitfield,
			Sources:    e.URIs,
			ErrorCode:  e.ErrorCode,
			ErrorText:  e.ErrorMessage,
			AddedAt:    e.AddedAt,
			FinishedAt: e.FinishedAt,
			History:    true,
		}
		if e.Status != "complete" {
			t.Completed = 0
		}
		if prev := a.byGID[t.GID]; prev != nil {
			if prev.Missing {
				t.Missing = true
			}
			*prev = *t
			t = prev
		}
		tasks = append(tasks, t)
		byGID[e.GID] = t
	}
	a.tasks = tasks
	a.byGID = byGID

	// A removed or filtered task must not stay in the selection: the list
	// bar counts its keys, so a stale gid would show one task too many.
	for _, gid := range a.sel.Keys() {
		if _, ok := byGID[gid]; !ok {
			a.sel.Delete(gid)
		}
	}

	for _, t := range a.tasks {
		prev := a.seen[t.GID]
		if t.Status == "active" {
			a.pushSpeed(t.GID, t.DownSpeed)
		} else if prev == "active" {
			// End the chart at zero when a download stops, rather than at
			// its last smoothed rate.
			a.pushSpeed(t.GID, 0)
		}
		if (t.Status == "complete" || t.Status == "error") && !a.recorded[t.GID] && !t.History {
			a.hist.Record(HistoryEntry{
				GID:          t.GID,
				Name:         t.Name,
				Dir:          t.Dir,
				URIs:         t.Sources,
				Total:        t.Total,
				NumPieces:    t.NumPieces,
				Bitfield:     t.Bitfield,
				Status:       t.Status,
				ErrorCode:    t.ErrorCode,
				ErrorMessage: t.ErrorText,
				AddedAt:      t.AddedAt,
				FinishedAt:   t.FinishedAt,
			})
			a.recorded[t.GID] = true
		}
		if t.Status == "complete" || t.Status == "error" {
			a.recorded[t.GID] = true
		}
		if prev != "" && prev != t.Status && !t.History {
			switch t.Status {
			case "complete":
				if a.cfg.NotifyComplete {
					a.notify(t, true)
				}
			case "error":
				if a.cfg.NotifyError {
					a.notify(t, false)
				}
			}
		}
		a.seen[t.GID] = t.Status
	}

	if len(a.firstSeen) > 2000 {
		next := map[string]time.Time{}
		for _, t := range a.tasks {
			if t.AddedAt.IsZero() {
				continue
			}
			next[t.GID] = t.AddedAt
		}
		a.firstSeen = next
	}
	if len(a.speedHist) > 300 {
		keep := map[string][]int64{}
		for gid := range a.byGID {
			if pts, ok := a.speedHist[gid]; ok {
				keep[gid] = pts
			}
		}
		a.speedHist = keep
	}
	if len(a.seen) > 2000 {
		keep := make(map[string]string, len(a.byGID))
		for gid := range a.byGID {
			if st, ok := a.seen[gid]; ok {
				keep[gid] = st
			}
		}
		a.seen = keep
	}
	if len(a.recorded) > 2000 {
		keep := make(map[string]bool, len(a.byGID))
		for gid := range a.byGID {
			if a.recorded[gid] {
				keep[gid] = true
			}
		}
		a.recorded = keep
	}
	if len(a.checks) > 300 {
		keep := make(map[string]*ChecksumState, len(a.byGID))
		for gid := range a.byGID {
			if st, ok := a.checks[gid]; ok {
				keep[gid] = st
			}
		}
		a.checks = keep
	}

	a.markMissingFiles()
	a.ensureSelection()
	a.syncWindowProgress()
	a.bump()
}

// markMissingFiles flags completed downloads whose file no longer exists
// where aria2 saved it, so the list says it was moved or deleted.
func (a *App) markMissingFiles() {
	if a.missingChecked == nil {
		a.missingChecked = map[string]bool{}
	}
	for _, t := range a.tasks {
		if t.Status != "complete" || a.missingChecked[t.GID] {
			continue
		}
		a.missingChecked[t.GID] = true
		path := t.PrimaryFile()
		if path == "" {
			continue
		}
		if _, err := os.Stat(path); err != nil {
			t.Missing = true
		}
	}
	if len(a.missingChecked) > 2000 {
		keep := make(map[string]bool, len(a.byGID))
		for gid := range a.byGID {
			if a.missingChecked[gid] {
				keep[gid] = true
			}
		}
		a.missingChecked = keep
	}
}

func (a *App) pushSpeed(gid string, speed int64) {
	pts := append(a.speedHist[gid], speed)
	if len(pts) > 34 {
		pts = append([]int64(nil), pts[len(pts)-34:]...)
	}
	a.speedHist[gid] = pts
}

func (a *App) visibleTasks() []*Task {
	a.rev.Get()
	q := strings.ToLower(strings.TrimSpace(a.query.Get()))
	filter := a.filter.Get()
	out := make([]*Task, 0, len(a.tasks))
	for _, t := range a.tasks {
		if !a.matchesFilter(t, filter) {
			continue
		}
		if q != "" {
			hay := strings.ToLower(t.Name + "\n" + t.Dir + "\n" + strings.Join(t.Sources, "\n"))
			if !strings.Contains(hay, q) {
				continue
			}
		}
		out = append(out, t)
	}
	sortMode := sortModeOf(a.sortLabel.Get())
	var less func(i, j int) bool
	switch sortMode {
	case SortName:
		less = func(i, j int) bool {
			return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
		}
	case SortSize:
		less = func(i, j int) bool { return out[i].Total > out[j].Total }
	case SortProgress:
		less = func(i, j int) bool { return out[i].Progress() > out[j].Progress() }
	case SortSpeed:
		less = func(i, j int) bool {
			return out[i].DownSpeed+out[i].UpSpeed > out[j].DownSpeed+out[j].UpSpeed
		}
	default:
		sort.SliceStable(out, func(i, j int) bool {
			ri, rj := statusRank(out[i].Status), statusRank(out[j].Status)
			if ri != rj {
				return ri < rj
			}
			// Active and queued tasks keep aria2's order (which the
			// queue's move actions change); stopped results show the
			// newest first, whatever order aria2 returns them in.
			if ri >= statusRank("error") {
				return out[i].FinishedAt.After(out[j].FinishedAt)
			}
			return false
		})
	}
	if less != nil {
		desc := a.sortDesc.Get()
		sort.SliceStable(out, func(i, j int) bool {
			if desc {
				return less(j, i)
			}
			return less(i, j)
		})
	}
	return out
}

func statusRank(s string) int {
	switch s {
	case "active":
		return 0
	case "waiting":
		return 1
	case "paused":
		return 2
	case "error":
		return 3
	case "complete":
		return 4
	default:
		return 5
	}
}

func (a *App) matchesFilter(t *Task, filter int) bool {
	switch Filter(filter) {
	case FilterDownloading:
		return t.Status == "active"
	case FilterWaiting:
		return t.Status == "waiting"
	case FilterPaused:
		return t.Status == "paused"
	case FilterComplete:
		return t.Status == "complete"
	case FilterFailed:
		return t.Status == "error"
	default:
		return true
	}
}

func (a *App) counts() (all, active, waiting, paused, complete, failed int) {
	for _, t := range a.tasks {
		all++
		switch t.Status {
		case "active":
			active++
		case "waiting":
			waiting++
		case "paused":
			paused++
		case "complete":
			complete++
		case "error":
			failed++
		}
	}
	return
}

func (a *App) ensureSelection() {
	if len(a.tasks) == 0 {
		a.selected.Set("")
		a.autoPicked = false
		return
	}
	if gid := a.selected.Peek(); gid != "" {
		if _, ok := a.byGID[gid]; ok {
			return
		}
		a.selected.Set("")
	}
	visible := a.visibleTasks()
	if len(visible) > 0 {
		gid := visible[0].GID
		a.selected.Set(gid)
		a.autoPicked = true
		if !a.sel.Has(gid) {
			a.sel.Add(gid)
		}
		return
	}
	a.selected.Set("")
}

func (a *App) selectedTask() *Task {
	gid := a.selected.Peek()
	if gid == "" {
		return nil
	}
	return a.byGID[gid]
}

func (a *App) selectedTasks() []*Task {
	if a.sel.Len() > 0 {
		inSel := make(map[string]bool, a.sel.Len())
		for _, gid := range a.sel.Keys() {
			inSel[gid] = true
		}
		var out []*Task
		for _, t := range a.visibleTasks() {
			if inSel[t.GID] {
				out = append(out, t)
				delete(inSel, t.GID)
			}
		}
		for _, t := range a.tasks {
			if inSel[t.GID] {
				out = append(out, t)
				delete(inSel, t.GID)
			}
		}
		if len(inSel) > 0 {
			rest := make([]string, 0, len(inSel))
			for gid := range inSel {
				rest = append(rest, gid)
			}
			sort.Strings(rest)
			for _, gid := range rest {
				if t, ok := a.byGID[gid]; ok {
					out = append(out, t)
				}
			}
		}
		return out
	}
	if t := a.selectedTask(); t != nil {
		return []*Task{t}
	}
	return nil
}

func (a *App) uiUpdate(fn func()) {
	w := a.win
	if w == nil {
		return
	}
	// Window.Update posts to the main thread even after the window is
	// destroyed, so state changes (such as clearing settingsBusy) still
	// happen without writing signals from a background goroutine.
	w.Update(func() {
		fn()
		a.bump()
	})
}

// RefreshNow asks for an immediate poll.
func (a *App) RefreshNow() {
	if a.rpc() == nil {
		return
	}
	if !a.refreshing.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer a.refreshing.Store(false)
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		snap, err := a.fetch(ctx)
		if err != nil {
			a.uiUpdate(func() {
				a.connErr = err.Error()
				if a.conn == ConnConnected {
					a.conn = ConnReconnecting
				}
			})
			return
		}
		a.applyAsync(snap)
	}()
}

// Reconnect retries the connection now.
func (a *App) Reconnect() {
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

func (a *App) notify(t *Task, ok bool) {
	title := "下载完成"
	body := t.Name
	if !ok {
		title = "下载失败"
		body = t.Name
		if t.ErrorCode > 0 || t.ErrorText != "" {
			body += " · " + t.ErrorDetail()
		}
	}
	n := mygo.NewNotification(mygo.NotificationOptions{
		ID:    "task:" + t.GID,
		Group: "downloads",
		Title: title,
		Body:  body,
	})
	gid := t.GID
	n.OnClick(func() {
		if a.win != nil {
			a.win.Show()
			a.win.Focus()
		}
		a.uiUpdate(func() {
			a.filter.Set(int(FilterAll))
			a.query.Set("")
			a.selected.Set(gid)
			a.autoPicked = true
		})
	})
	go func() { _ = n.Show() }()
}

func (a *App) syncWindowProgress() {
	if a.win == nil {
		return
	}
	active := 0
	var done, total int64
	for _, t := range a.tasks {
		if t.History {
			continue
		}
		if t.Status == "active" || t.Status == "paused" || t.Status == "waiting" {
			active++
			done += t.Completed
			total += t.Total
		}
	}
	if active == 0 || total <= 0 {
		a.win.SetProgressBar(mygo.ProgressBar{})
		return
	}
	a.win.SetProgressBar(mygo.ProgressBar{Value: float64(done) / float64(total)})
}

func (a *App) toastf(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	a.uiUpdate(func() {
		a.toast = msg
		a.toastSeq.Set(a.toastSeq.Peek() + 1)
	})
}

// Shutdown stops polling and the managed aria2.
func (a *App) Shutdown() {
	if a.cancel != nil {
		a.cancel()
	}
	a.hist.Save()
	cfg := a.configCopy()
	_ = cfg.Save(a.cfgPath)
	if d := a.daemonHandle(); d != nil {
		d.Stop()
	}
}

// Quitting reports whether the app is on its way out.
func (a *App) Quitting() bool { return a.quitting }

// SetQuitting marks the app as quitting, so closing a window really closes it.
func (a *App) SetQuitting(v bool) { a.quitting = v }

func sleep(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

func boolString(v bool) string {
	if v {
		return "true"
	}
	return "false"
}

// MakeDirs ensures the app's directories exist.
func MakeDirs(cfg Config) error {
	for _, dir := range []string{cfg.DataDir, filepath.Dir(cfg.LogFile), cfg.DownloadDir} {
		if dir == "" {
			continue
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return nil
}
