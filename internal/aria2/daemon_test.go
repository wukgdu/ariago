package aria2

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func TestDaemonIntegration(t *testing.T) {
	if os.Getenv("ARIA2_INTEGRATION") == "" {
		t.Skip("set ARIA2_INTEGRATION=1 to run with a real aria2c")
	}
	if _, err := os.Stat("/usr/bin/aria2c"); err != nil {
		t.Skip("aria2c not installed")
	}
	dir := t.TempDir()
	port := freePort(t)
	payload := make([]byte, 512<<10)
	for i := range payload {
		payload[i] = byte(i)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "524288")
		_, _ = w.Write(payload)
	}))
	defer srv.Close()

	d := NewDaemon(DaemonConfig{
		Host:           "127.0.0.1",
		Port:           port,
		Secret:         "test-secret",
		Aria2Path:      "aria2c",
		DownloadDir:    filepath.Join(dir, "downloads"),
		SessionFile:    filepath.Join(dir, "aria2.session"),
		LogFile:        filepath.Join(dir, "aria2.log"),
		MaxConcurrent:  1,
		Split:          1,
		FileAllocation: "none",
	})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := d.Ensure(ctx); err != nil {
		t.Fatal(err)
	}
	defer d.Stop()
	if d.secretFile != "" {
		t.Fatal("temporary aria2 config was not removed after startup")
	}
	if d.Version() == "" {
		t.Fatal("no version")
	}
	if !d.Owned() {
		t.Fatal("daemon should be owned")
	}
	gid, err := d.Client().AddURI(ctx, []string{srv.URL + "/file.bin"}, map[string]any{
		"dir":   filepath.Join(dir, "downloads"),
		"split": "1",
		"out":   "file.bin",
	})
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(15 * time.Second)
	for {
		s, err := d.Client().TellStatus(ctx, gid)
		if err != nil {
			t.Fatal(err)
		}
		if s.Status == "complete" {
			break
		}
		if s.Status == "error" {
			t.Fatalf("download failed: %s", ErrorText(s.Error()))
		}
		if time.Now().After(deadline) {
			t.Fatalf("download did not finish: %s", s.Status)
		}
		time.Sleep(100 * time.Millisecond)
	}
	got, err := os.ReadFile(filepath.Join(dir, "downloads", "file.bin"))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(payload) {
		t.Fatalf("downloaded %d bytes, want %d", len(got), len(payload))
	}
	d.Stop()
	if PortOpen("127.0.0.1", port) {
		t.Fatal("port still open after Stop")
	}
}

func TestRuntimeConfKeepsUserConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	if err := os.MkdirAll(filepath.Join(home, ".aria2"), 0o755); err != nil {
		t.Fatal(err)
	}
	userConf := filepath.Join(home, ".aria2", "aria2.conf")
	if err := os.WriteFile(userConf, []byte("max-tries=9\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	sessionDir := t.TempDir()
	stale := filepath.Join(sessionDir, "ariago-aria2-stale.conf")
	if err := os.WriteFile(stale, []byte("rpc-secret=stale\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	d := NewDaemon(DaemonConfig{Secret: "s3cret", SessionFile: filepath.Join(sessionDir, "aria2.session")})
	path, err := d.writeRuntimeConf()
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatalf("stale temporary conf was not removed: %v", err)
	}
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(path)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "max-tries=9") || !strings.Contains(string(data), "rpc-secret=s3cret") {
		t.Fatalf("runtime conf = %q, want user config plus secret", data)
	}
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0o600 {
		t.Fatalf("runtime conf mode = %o, want 600", st.Mode().Perm())
	}
}

func TestRuntimeConfExplicitPath(t *testing.T) {
	custom := filepath.Join(t.TempDir(), "custom.conf")
	if err := os.WriteFile(custom, []byte("max-tries=7\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	d := NewDaemon(DaemonConfig{
		Secret:      "s3cret",
		Aria2Conf:   custom,
		SessionFile: filepath.Join(t.TempDir(), "aria2.session"),
	})
	path, err := d.writeRuntimeConf()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(path)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "max-tries=7") || !strings.Contains(string(data), "rpc-secret=s3cret") {
		t.Fatalf("runtime conf = %q, want custom config plus secret", data)
	}
}

func TestRuntimeConfExplicitPathMissing(t *testing.T) {
	d := NewDaemon(DaemonConfig{
		Secret:      "s3cret",
		Aria2Conf:   filepath.Join(t.TempDir(), "missing.conf"),
		SessionFile: filepath.Join(t.TempDir(), "aria2.session"),
	})
	if _, err := d.writeRuntimeConf(); err == nil {
		t.Fatal("missing explicit aria2.conf should fail")
	}
}
