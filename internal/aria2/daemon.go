package aria2

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	// ErrUnauthorized means an aria2 is listening but rejects our secret.
	ErrUnauthorized = errors.New("aria2 RPC secret 不正确")
	// ErrPortBusy means something else listens on the configured port.
	ErrPortBusy = errors.New("RPC 端口已被占用")
	// ErrAttachOnly means no aria2 was found and starting one is disabled.
	ErrAttachOnly = errors.New("未找到正在运行的 aria2")
)

// DaemonConfig configures the managed aria2c process.
type DaemonConfig struct {
	Host             string
	Port             int
	Secret           string
	Aria2Path        string
	Aria2Conf        string
	DownloadDir      string
	SessionFile      string
	LogFile          string
	MaxConcurrent    int
	Split            int
	MaxConnPerServer int
	MinSplitSize     int64
	FileAllocation   string
	MaxTries         int
	Timeout          int
	UserAgent        string
	Proxy            string
	AttachOnly       bool
	ExtraArgs        []string
}

// Daemon owns the aria2c process when it starts one.
type Daemon struct {
	cfg         DaemonConfig
	client      *Client
	cmd         *exec.Cmd
	logFile     *os.File
	owned       bool
	version     string
	done        chan error
	once        sync.Once
	secretFile  string
	procKill    func()
	procCleanup func()
}

// NewDaemon creates a manager for the aria2 described by cfg.
func NewDaemon(cfg DaemonConfig) *Daemon {
	if cfg.Host == "" {
		cfg.Host = "127.0.0.1"
	}
	if cfg.Port == 0 {
		cfg.Port = 6800
	}
	return &Daemon{
		cfg:    cfg,
		client: NewClient(cfg.Host, cfg.Port, cfg.Secret),
	}
}

// Client is the RPC client for the managed aria2.
func (d *Daemon) Client() *Client { return d.client }

// Owned reports whether this app started the aria2 process.
func (d *Daemon) Owned() bool { return d.owned }

// Version is the aria2 version found when connecting.
func (d *Daemon) Version() string { return d.version }

// PortOpen reports whether something accepts TCP connections at host:port.
func PortOpen(host string, port int) bool {
	if host == "" {
		host = "127.0.0.1"
	}
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, strconv.Itoa(port)), 400*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

// Ensure attaches to an existing aria2, or starts one when none is there.
func (d *Daemon) Ensure(ctx context.Context) error {
	if !PortOpen(d.cfg.Host, d.cfg.Port) {
		if d.cfg.AttachOnly {
			return ErrAttachOnly
		}
		return d.start(ctx)
	}
	probeCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	v, err := d.client.Version(probeCtx)
	if err == nil {
		d.version = v.Version
		return nil
	}
	if IsUnauthorized(err) && d.cfg.Secret == "" {
		return fmt.Errorf("%w：端口 %d 上的 aria2 需要 RPC secret，请在设置中填写", ErrUnauthorized, d.cfg.Port)
	}
	if IsUnauthorized(err) && d.cfg.Secret != "" {
		// A user-started aria2 may run without a secret. Try that before
		// reporting a mismatch.
		noAuth := NewClient(d.cfg.Host, d.cfg.Port, "")
		noAuthCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		v, err2 := noAuth.Version(noAuthCtx)
		cancel()
		if err2 == nil {
			d.client = noAuth
			d.version = v.Version
			return nil
		}
		return fmt.Errorf("%w：端口 %d 上已有 aria2，但 secret 不匹配", ErrUnauthorized, d.cfg.Port)
	}
	if d.cfg.AttachOnly {
		return fmt.Errorf("%w：端口 %d 上的服务不是可用的 aria2（%v）", ErrAttachOnly, d.cfg.Port, err)
	}
	return fmt.Errorf("%w：端口 %d 上的服务不是可用的 aria2（%v）", ErrPortBusy, d.cfg.Port, err)
}

func (d *Daemon) start(ctx context.Context) error {
	binary := d.cfg.Aria2Path
	if binary == "" {
		binary = "aria2c"
	}
	if resolved, err := exec.LookPath(binary); err == nil {
		binary = resolved
	} else if !strings.ContainsRune(binary, filepath.Separator) {
		return fmt.Errorf("找不到 aria2c：%w", err)
	}

	if d.cfg.DownloadDir != "" {
		if err := os.MkdirAll(d.cfg.DownloadDir, 0o755); err != nil {
			return fmt.Errorf("无法创建下载目录: %w", err)
		}
	}
	if d.cfg.SessionFile != "" {
		if err := os.MkdirAll(filepath.Dir(d.cfg.SessionFile), 0o755); err != nil {
			return fmt.Errorf("无法创建会话目录: %w", err)
		}
		if _, err := os.Stat(d.cfg.SessionFile); os.IsNotExist(err) {
			if err := os.WriteFile(d.cfg.SessionFile, nil, 0o600); err != nil {
				return fmt.Errorf("无法创建会话文件: %w", err)
			}
		}
	}

	logPath := d.cfg.LogFile
	if logPath != "" {
		if err := os.MkdirAll(filepath.Dir(logPath), 0o755); err != nil {
			return fmt.Errorf("无法创建日志目录: %w", err)
		}
		f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			return fmt.Errorf("无法打开日志文件: %w", err)
		}
		d.logFile = f
	}

	args := d.args()
	if d.cfg.Secret != "" {
		path, err := d.writeRuntimeConf()
		if err != nil {
			d.closeLog()
			return err
		}
		d.secretFile = path
		args = append(args, "--conf-path="+path)
	}
	cmd := exec.Command(binary, args...)
	cmd.Stdout = d.logFile
	cmd.Stderr = d.logFile
	configureProcess(cmd)
	if err := cmd.Start(); err != nil {
		d.closeLog()
		return fmt.Errorf("无法启动 aria2c: %w", err)
	}
	d.cmd = cmd
	d.owned = true
	d.procKill, d.procCleanup = containProcess(cmd)
	d.done = make(chan error, 1)
	go func() { d.done <- cmd.Wait() }()

	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case err := <-d.done:
			d.owned = false
			d.closeLog()
			return fmt.Errorf("aria2c 启动后退出了（%v）\n%s", err, d.tailLog())
		default:
		}
		probeCtx, cancel := context.WithTimeout(ctx, time.Second)
		v, err := d.client.Version(probeCtx)
		cancel()
		if err == nil {
			d.version = v.Version
			if d.secretFile != "" {
				_ = os.Remove(d.secretFile)
				d.secretFile = ""
			}
			return nil
		}
		time.Sleep(120 * time.Millisecond)
	}
	d.Stop()
	return fmt.Errorf("aria2c 没有在 10 秒内就绪\n%s", d.tailLog())
}

// writeRuntimeConf writes a temporary aria2 config with our secret while
// keeping the contents of the user's default aria2.conf, since passing
// --conf-path replaces aria2's default config path.
func (d *Daemon) writeRuntimeConf() (string, error) {
	var data []byte
	confPath := strings.TrimSpace(d.cfg.Aria2Conf)
	explicit := confPath != ""
	if explicit {
		if strings.HasPrefix(confPath, "~/") || strings.HasPrefix(confPath, `~\`) {
			if home, err := os.UserHomeDir(); err == nil && home != "" {
				confPath = filepath.Join(home, confPath[2:])
			}
		}
	} else if home, err := os.UserHomeDir(); err == nil && home != "" {
		confPath = filepath.Join(home, ".aria2", "aria2.conf")
	}
	if confPath != "" {
		old, err := os.ReadFile(confPath)
		if err == nil {
			data = old
		} else if explicit {
			return "", fmt.Errorf("无法读取 aria2.conf %s: %w", confPath, err)
		} else if !os.IsNotExist(err) {
			log.Printf("aria2: read default config: %v", err)
		}
	}
	var buf strings.Builder
	if len(data) > 0 {
		buf.Write(data)
		if !strings.HasSuffix(string(data), "\n") {
			buf.WriteByte('\n')
		}
	}
	buf.WriteString("rpc-secret=" + d.cfg.Secret + "\n")
	dir := os.TempDir()
	if d.cfg.SessionFile != "" {
		dir = filepath.Dir(d.cfg.SessionFile)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", fmt.Errorf("无法写入 aria2 临时配置: %w", err)
		}
	}
	// Remove configs left behind by a previous crash; the app is single
	// instance, so none of these belongs to a running instance.
	if old, err := filepath.Glob(filepath.Join(dir, "ariago-aria2-*.conf")); err == nil {
		for _, p := range old {
			_ = os.Remove(p)
		}
	}
	f, err := os.CreateTemp(dir, "ariago-aria2-*.conf")
	if err != nil {
		return "", fmt.Errorf("无法写入 aria2 临时配置: %w", err)
	}
	path := f.Name()
	if _, err := f.WriteString(buf.String()); err != nil {
		_ = f.Close()
		_ = os.Remove(path)
		return "", fmt.Errorf("无法写入 aria2 临时配置: %w", err)
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(path)
		return "", fmt.Errorf("无法写入 aria2 临时配置: %w", err)
	}
	return path, nil
}

// args builds the aria2c command line, clamped to what aria2 accepts:
// split is unbounded, but connections per server are 1-16, and
// min-split-size is 1M-1024M.
func (d *Daemon) args() []string {
	args := []string{
		"--enable-rpc=true",
		"--rpc-listen-all=false",
		"--rpc-listen-port=" + strconv.Itoa(d.cfg.Port),
		"--rpc-max-request-size=16M",
		"--stop-with-process=" + strconv.Itoa(os.Getpid()),
		"--save-session-interval=30",
		"--max-concurrent-downloads=" + strconv.Itoa(clampInt(maxInt(d.cfg.MaxConcurrent, 5), 1, 16)),
		"--file-allocation=" + defaultString(d.cfg.FileAllocation, "none"),
		"--max-tries=" + strconv.Itoa(maxInt(d.cfg.MaxTries, 5)),
		"--timeout=" + strconv.Itoa(maxInt(d.cfg.Timeout, 60)),
		"--connect-timeout=30",
		"--summary-interval=0",
		"--console-log-level=warn",
		"--seed-time=0",
	}
	if d.cfg.DownloadDir != "" {
		args = append(args, "--dir="+d.cfg.DownloadDir)
	}
	if d.cfg.SessionFile != "" {
		args = append(args, "--save-session="+d.cfg.SessionFile, "--input-file="+d.cfg.SessionFile)
	}
	if d.cfg.Split > 0 {
		args = append(args, "--split="+strconv.Itoa(clampInt(d.cfg.Split, 1, 64)))
	}
	if d.cfg.MaxConnPerServer > 0 {
		args = append(args, "--max-connection-per-server="+
			strconv.Itoa(clampInt(d.cfg.MaxConnPerServer, 1, 16)))
	}
	if d.cfg.MinSplitSize > 0 {
		args = append(args, "--min-split-size="+
			strconv.FormatInt(clampInt64(d.cfg.MinSplitSize, 1<<20, 1<<30), 10))
	}
	if d.cfg.UserAgent != "" {
		args = append(args, "--user-agent="+d.cfg.UserAgent)
	}
	if d.cfg.Proxy != "" {
		args = append(args, "--all-proxy="+d.cfg.Proxy)
	}
	return append(args, d.cfg.ExtraArgs...)
}

// Stop saves the session and stops the aria2 process this app started.
func (d *Daemon) Stop() {
	d.once.Do(func() {
		if !d.owned || d.cmd == nil || d.cmd.Process == nil {
			d.closeLog()
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		_ = d.client.SaveSession(ctx)
		_ = d.client.Shutdown(ctx)
		cancel()

		if d.done != nil {
			select {
			case <-d.done:
			case <-time.After(4 * time.Second):
				if d.procKill != nil {
					d.procKill()
				}
				select {
				case <-d.done:
				case <-time.After(2 * time.Second):
					log.Printf("aria2: process %d was not reaped after kill", d.cmd.Process.Pid)
				}
			}
		}
		d.owned = false
		d.closeLog()
	})
}

func (d *Daemon) closeLog() {
	if d.logFile != nil {
		_ = d.logFile.Close()
		d.logFile = nil
	}
	if d.secretFile != "" {
		_ = os.Remove(d.secretFile)
		d.secretFile = ""
	}
	if d.procCleanup != nil {
		d.procCleanup()
		d.procCleanup = nil
		d.procKill = nil
	}
}

func (d *Daemon) tailLog() string {
	if d.cfg.LogFile == "" {
		return ""
	}
	f, err := os.Open(d.cfg.LogFile)
	if err != nil {
		return ""
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return ""
	}
	const n = 4096
	off := st.Size() - n
	if off < 0 {
		off = 0
	}
	buf := make([]byte, st.Size()-off)
	if _, err := f.ReadAt(buf, off); err != nil {
		return ""
	}
	lines := strings.Split(strings.TrimSpace(string(buf)), "\n")
	if len(lines) > 8 {
		lines = lines[len(lines)-8:]
	}
	return strings.Join(lines, "\n")
}

func maxInt(v, def int) int {
	if v > 0 {
		return v
	}
	return def
}

// clampInt keeps v within lo..hi.
func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// clampInt64 keeps v within lo..hi.
func clampInt64(v, lo, hi int64) int64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func defaultString(v, def string) string {
	if v != "" {
		return v
	}
	return def
}
