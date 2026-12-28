package app

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Connection modes.
const (
	ModeAuto    = "auto"    // attach to a running aria2, else start one
	ModeManaged = "managed" // always start and own aria2c
	ModeAttach  = "attach"  // only attach to a running aria2
)

// Theme modes.
const (
	ThemeSystem = "system"
	ThemeLight  = "light"
	ThemeDark   = "dark"
)

// min-split-size bounds aria2 accepts, and the default the app uses. A
// smaller value lets aria2 split the remaining ranges further, so more
// connections stay busy until the end of a download.
const (
	MinSplitMin     int64 = 1 << 20
	MinSplitMax     int64 = 1 << 30
	DefaultMinSplit       = "4M"
)

// History retention bounds, shared by validation and the settings dialog.
const (
	historyLimitMin = 50
	historyLimitMax = 5000
)

// Config is AriaGo's persistent configuration.
type Config struct {
	Mode      string `json:"mode"`
	Port      int    `json:"port"`
	Secret    string `json:"secret"`
	Aria2     string `json:"aria2Path"`
	Aria2Conf string `json:"aria2Conf"`
	DataDir   string `json:"-"`

	DownloadDir   string `json:"downloadDir"`
	SessionFile   string `json:"sessionFile"`
	LogFile       string `json:"logFile"`
	HistoryFile   string `json:"-"`
	MaxConcurrent int    `json:"maxConcurrent"`
	Split         int    `json:"split"`
	MaxConnPerSrv int    `json:"maxConnectionPerServer"`
	MinSplitSize  string `json:"minSplitSize"`
	FileAlloc     string `json:"fileAllocation"`
	MaxTries      int    `json:"maxTries"`
	Timeout       int    `json:"timeout"`
	GlobalDown    string `json:"globalDownloadLimit"`
	GlobalUp      string `json:"globalUploadLimit"`
	UserAgent     string `json:"userAgent"`
	Proxy         string `json:"proxy"`
	ProxyUser     string `json:"proxyUser"`
	ProxyPass     string `json:"proxyPassword"`

	Theme          string   `json:"theme"`
	CloseToTray    bool     `json:"closeToTray"`
	NotifyComplete bool     `json:"notifyComplete"`
	NotifyError    bool     `json:"notifyError"`
	StartPaused    bool     `json:"startPaused"`
	AutoStart      bool     `json:"autoStart"`
	HistoryLimit   int      `json:"historyLimit"`
	SplitPercent   float32  `json:"splitPercent"`
	ShowDetail     bool     `json:"showDetail"`
	Sort           string   `json:"sort"`
	SortDesc       bool     `json:"sortDesc"`
	RecentDirs     []string `json:"recentDirs"`
	LastAddDir     string   `json:"lastAddDir,omitempty"` // migrated into RecentDirs
	TrayHintShown  bool     `json:"trayHintShown"`
}

// DefaultConfig returns a configuration using the given directories.
func DefaultConfig(dataDir, downloadDir, logDir string) Config {
	return Config{
		Mode:           ModeAuto,
		Port:           6800,
		Secret:         randomSecret(),
		DataDir:        dataDir,
		DownloadDir:    downloadDir,
		SessionFile:    filepath.Join(dataDir, "aria2.session"),
		LogFile:        filepath.Join(logDir, "aria2.log"),
		HistoryFile:    filepath.Join(dataDir, "history.json"),
		MaxConcurrent:  5,
		Split:          16,
		MaxConnPerSrv:  16,
		MinSplitSize:   DefaultMinSplit,
		FileAlloc:      "none",
		MaxTries:       5,
		Timeout:        60,
		Theme:          ThemeLight,
		CloseToTray:    true,
		NotifyComplete: true,
		NotifyError:    true,
		HistoryLimit:   500,
		SplitPercent:   68,
		ShowDetail:     true,
		Sort:           sortLabels[0],
	}
}

func randomSecret() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "ariago"
	}
	return hex.EncodeToString(b[:])
}

// Normalize fills defaults for missing or out-of-range values.
func (c *Config) Normalize(def Config) {
	c.Secret = strings.TrimSpace(c.Secret)
	if c.Mode != ModeManaged && c.Mode != ModeAttach {
		c.Mode = ModeAuto
	}
	if c.Port < 1024 || c.Port > 65535 {
		c.Port = def.Port
	}
	if c.Aria2 == "" {
		c.Aria2 = "aria2c"
	}
	c.Aria2Conf = strings.TrimSpace(c.Aria2Conf)
	if c.DownloadDir == "" {
		c.DownloadDir = def.DownloadDir
	}
	if c.SessionFile == "" {
		c.SessionFile = def.SessionFile
	}
	if c.LogFile == "" {
		c.LogFile = def.LogFile
	}
	if c.HistoryFile == "" {
		c.HistoryFile = def.HistoryFile
	}
	if c.DataDir == "" {
		c.DataDir = def.DataDir
	}
	if c.MaxConcurrent < 1 || c.MaxConcurrent > 16 {
		c.MaxConcurrent = def.MaxConcurrent
	}
	if c.Split < 1 || c.Split > 64 {
		c.Split = def.Split
	}
	if c.MaxConnPerSrv < 1 || c.MaxConnPerSrv > 16 {
		c.MaxConnPerSrv = def.MaxConnPerSrv
	}
	if n, err := ParseSize(c.MinSplitSize); err != nil || n < MinSplitMin || n > MinSplitMax {
		c.MinSplitSize = def.MinSplitSize
	}
	switch c.FileAlloc {
	case "none", "prealloc", "trunc", "falloc":
	default:
		c.FileAlloc = def.FileAlloc
	}
	if c.MaxTries < 0 {
		c.MaxTries = def.MaxTries
	}
	if c.Timeout < 1 {
		c.Timeout = def.Timeout
	}
	if c.Theme != ThemeLight && c.Theme != ThemeDark {
		c.Theme = ThemeSystem
	}
	if c.HistoryLimit < historyLimitMin || c.HistoryLimit > historyLimitMax {
		c.HistoryLimit = def.HistoryLimit
	}
	if c.SplitPercent < 40 || c.SplitPercent > 85 {
		c.SplitPercent = def.SplitPercent
	}
	if !isSortLabel(c.Sort) {
		c.Sort = def.Sort
	}
	c.RecentDirs = normalizeRecentDirs(c.RecentDirs)
	if len(c.RecentDirs) == 0 && c.LastAddDir != "" {
		c.RecentDirs = normalizeRecentDirs([]string{c.LastAddDir})
	}
	c.LastAddDir = ""
}

// recentDirLimit is how many download folders the new-task dialog offers.
const recentDirLimit = 3

// normalizeRecentDirs keeps the newest folders, without blanks or repeats.
func normalizeRecentDirs(dirs []string) []string {
	out := make([]string, 0, recentDirLimit)
	for _, d := range dirs {
		d = strings.TrimSpace(d)
		if d == "" {
			continue
		}
		seen := false
		for _, o := range out {
			if o == d {
				seen = true
				break
			}
		}
		if seen {
			continue
		}
		out = append(out, d)
		if len(out) == recentDirLimit {
			break
		}
	}
	return out
}

// LoadConfig reads path, creating a default configuration when it does not
// exist yet.
func LoadConfig(path string, def Config) (Config, error) {
	cfg := def
	data, err := os.ReadFile(path)
	switch {
	case err == nil:
		if err := json.Unmarshal(data, &cfg); err != nil {
			return cfg, fmt.Errorf("配置文件格式错误: %w", err)
		}
	case errors.Is(err, os.ErrNotExist):
		cfg = def
	default:
		return cfg, err
	}
	cfg.Normalize(def)
	return cfg, nil
}

// Save writes the configuration with owner-only permissions.
func (c Config) Save(path string) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, append(data, '\n'), 0o600)
}

// writeFileAtomic writes data to a fresh file with perm, flushes it, and
// renames it over path, so concurrent saves cannot share a temp file and a
// pre-existing loose-permission temp file is never reused.
func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	fail := func(err error) error {
		_ = f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := f.Chmod(perm); err != nil {
		return fail(err)
	}
	if _, err := f.Write(data); err != nil {
		return fail(err)
	}
	if err := f.Sync(); err != nil {
		return fail(err)
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// MinSplitBytes returns the configured --min-split-size in bytes, or the
// default when the stored value is missing or out of range.
func (c Config) MinSplitBytes() int64 {
	if n, err := ParseSize(c.MinSplitSize); err == nil && n >= MinSplitMin && n <= MinSplitMax {
		return n
	}
	return 4 << 20
}

// DaemonConfig builds the process configuration from c.
func (c Config) DaemonConfig() (host string, port int, secret string) {
	return "127.0.0.1", c.Port, c.Secret
}

// BasicGlobalOptions are the aria2 global options accepted by older
// aria2 releases as well.
func (c Config) BasicGlobalOptions() map[string]any {
	down := c.GlobalDown
	if down == "" {
		down = "0"
	}
	up := c.GlobalUp
	if up == "" {
		up = "0"
	}
	return map[string]any{
		"max-concurrent-downloads":   fmt.Sprint(c.MaxConcurrent),
		"file-allocation":            c.FileAlloc,
		"max-tries":                  fmt.Sprint(c.MaxTries),
		"timeout":                    fmt.Sprint(c.Timeout),
		"max-overall-download-limit": down,
		"max-overall-upload-limit":   up,
		"user-agent":                 c.UserAgent,
		"all-proxy":                  c.Proxy,
		"all-proxy-user":             c.ProxyUser,
		"all-proxy-passwd":           c.ProxyPass,
	}
}

// GlobalOptions are the aria2 settings that can change at runtime.
func (c Config) GlobalOptions() map[string]any {
	opts := c.BasicGlobalOptions()
	opts["dir"] = c.DownloadDir
	opts["split"] = fmt.Sprint(min(max(c.Split, 1), 64))
	opts["max-connection-per-server"] = fmt.Sprint(min(max(c.MaxConnPerSrv, 1), 16))
	opts["min-split-size"] = fmt.Sprint(c.MinSplitBytes())
	return opts
}

// Validate checks the connection-related settings.
func (c Config) Validate() error {
	var problems []string
	if c.Port < 1024 || c.Port > 65535 {
		problems = append(problems, "端口应在 1024–65535 之间")
	}
	if c.DownloadDir == "" {
		problems = append(problems, "下载目录不能为空")
	}
	if c.MaxConcurrent < 1 || c.MaxConcurrent > 16 {
		problems = append(problems, "同时下载数应在 1–16 之间")
	}
	if c.Split < 1 || c.Split > 64 {
		problems = append(problems, "单任务连接数应在 1–64 之间")
	}
	if c.MaxConnPerSrv < 1 || c.MaxConnPerSrv > 16 {
		problems = append(problems, "每服务器连接数应在 1–16 之间")
	}
	if n, err := ParseSize(c.MinSplitSize); err != nil || n < MinSplitMin || n > MinSplitMax {
		problems = append(problems, "分段大小应在 1M–1024M 之间")
	}
	if c.HistoryLimit < historyLimitMin || c.HistoryLimit > historyLimitMax {
		problems = append(problems, fmt.Sprintf("历史记录保留数量应在 %d–%d 之间", historyLimitMin, historyLimitMax))
	}
	for _, s := range []struct {
		name, value string
	}{{"全局下载限速", c.GlobalDown}, {"全局上传限速", c.GlobalUp}} {
		if strings.TrimSpace(s.value) == "" {
			continue
		}
		if _, err := ParseSize(s.value); err != nil {
			problems = append(problems, s.name+"格式不正确")
		}
	}
	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "；"))
	}
	return nil
}
