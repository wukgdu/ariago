package app

import (
	"fmt"
	"image/png"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/wukgdu/ariago/internal/aria2"
)

func TestRenderSnapshot(t *testing.T) {
	path := os.Getenv("ARIA_SHOT")
	if path == "" {
		t.Skip("set ARIA_SHOT to write a snapshot")
	}
	cfg := DefaultConfig(t.TempDir(), "~/Downloads", t.TempDir())
	cfg.Theme = ThemeLight
	a := New(cfg, "")
	a.conn = ConnConnected
	a.version = "1.37.0"
	now := time.Now()
	seed := []struct {
		gid, name, status string
		total, done       int64
		speed             int64
		conns             int
		host              string
		bitfield          string
		errCode           int
		age               time.Duration
	}{
		{"6f3a9c21", "ubuntu-24.04.1-desktop-amd64.iso", "active", 5583457485, 3023656960, 13002342, 16, "releases.ubuntu.com", "f0", 0, 0},
		{"1b2c3d4e", "Fedora-Workstation-Live-41.iso", "active", 2254857830, 611529523, 7130317, 8, "download.fedoraproject.org", "", 0, 0},
		{"9a8b7c6d", "go1.27.4.linux-amd64.tar.gz", "waiting", 81788928, 0, 0, 0, "go.dev/dl", "", 0, 0},
		{"5e4f3a2b", "k8s-docs-2026.zip", "paused", 432013312, 77742080, 0, 0, "github.com/kubernetes/website", "", 0, 0},
		{"0c1d2e3f", "blender-4.3.0-linux-x64.tar.xz", "complete", 327155712, 327155712, 0, 0, "mirror.blender.org", "ffffffff", 0, 30 * time.Minute},
		{"7a6b5c4d", "python-3.13-docs.pdf", "error", 25821184, 0, 0, 0, "docs.python.org", "", 24, 3 * time.Hour},
	}
	for _, s := range seed {
		task := &Task{
			GID: s.gid, Name: s.name, Status: s.status, Total: s.total, Completed: s.done,
			DownSpeed: s.speed, Connections: s.conns, Dir: "~/Downloads",
			Sources: []string{"https://" + s.host + "/" + s.name}, Bitfield: s.bitfield,
			ErrorCode: s.errCode, AddedAt: now.Add(-time.Hour), FinishedAt: now.Add(-s.age),
			Files: []aria2.File{{Path: "~/Downloads/" + s.name, Length: fmt.Sprint(s.total), CompletedLength: fmt.Sprint(s.done)}},
		}
		if s.status == "complete" {
			task.FinishedAt = now.Add(-s.age)
		}
		a.tasks = append(a.tasks, task)
		a.byGID[task.GID] = task
		if s.status == "active" {
			for i := 0; i < 60; i++ {
				v := int64(6_000_000 + (i%9)*400_000 + (i%5)*120_000)
				a.speedHist[task.GID] = append(a.speedHist[task.GID], v)
			}
		}
	}
	a.selected.Set("6f3a9c21")
	a.autoPicked = true
	a.cfg.SplitPercent = 68
	a.splitPct.Set(68)
	a.showPane = true

	if os.Getenv("ARIA_SHOT_MODE") == "dark" {
		a.cfg.Theme = ThemeDark
	}
	switch os.Getenv("ARIA_SHOT_MODE") {
	case "add":
		a.addOpen.Set(true)
		a.add.URLs = "https://releases.ubuntu.com/24.04.1/ubuntu-24.04.1-desktop-amd64.iso\nhttps://mirrors.aliyun.com/ubuntu-releases/24.04.1/ubuntu-24.04.1-desktop-amd64.iso"
		a.add.Out = "ubuntu-24.04.1-desktop-amd64.iso"
		a.add.Speed = "5M"
		a.add.Mirror = true
		a.loadAddSignals()
	case "add-advanced":
		a.addOpen.Set(true)
		a.add.Advanced = true
		a.addS.Advanced.Set(true)
		a.add.URLs = "https://example.com/file.zip"
		a.add.Referer = "https://example.com/"
		a.add.Cookie = "session=abc"
		a.add.UserAgent = "Mozilla/5.0"
		a.add.Proxy = "http://127.0.0.1:7890"
		a.add.User = "user"
		a.add.Pass = "pass"
		a.loadAddSignals()
	case "settings":
		a.settingsOpen.Set(true)
		a.settingsTab.Set("connection")
		a.settingsMsg.Set("连接成功 · aria2 1.37.0")
	case "settings-about":
		a.settingsOpen.Set(true)
		a.settingsTab.Set("about")
	case "settings-general":
		a.settingsOpen.Set(true)
		a.settingsTab.Set("general")
	case "settings-speed":
		a.settingsOpen.Set(true)
		a.settingsTab.Set("speed")
	case "settings-advanced":
		a.settingsOpen.Set(true)
		a.settingsTab.Set("advanced")
	case "confirm":
		a.selected.Set("6f3a9c21")
		a.sel.Clear()
		a.sel.Add(a.selected.Peek())
		a.RemoveSelected()
	case "checksum":
		a.selected.Set("0c1d2e3f")
		st := a.checksumState("0c1d2e3f")
		st.Expected = "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
		st.ExpectedSig.Set(st.Expected)
		st.Computed = st.Expected
		st.HasResult = true
		st.Compared = true
		st.Match = true
	case "empty":
		a.tasks = nil
		a.byGID = map[string]*Task{}
		a.selected.Set("")
	}

	h := 800
	if v := os.Getenv("ARIA_SHOT_H"); v != "" {
		fmt.Sscan(v, &h)
	}
	img := ui.Render(a.View, 1280, h, 1)
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
