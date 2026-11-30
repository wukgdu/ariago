package aria2

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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
