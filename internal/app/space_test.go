package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSpaceError(t *testing.T) {
	if err := spaceError(100, 1<<30); err != nil {
		t.Errorf("small file in a large folder: %v", err)
	}
	if err := spaceError(1<<30, 1<<20); err == nil || !strings.Contains(err.Error(), "磁盘空间不足") {
		t.Errorf("file larger than the folder: %v", err)
	}
	if err := spaceError(0, 0); err != nil {
		t.Errorf("unknown sizes should not warn: %v", err)
	}
}

func TestRemoteSize(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodHead {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Length", "12345")
	}))
	defer srv.Close()

	if got := remoteSize(context.Background(), srv.URL+"/file.iso"); got != 12345 {
		t.Fatalf("remoteSize = %d, want 12345", got)
	}
}

func TestRemoteSizeUnknown(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusMethodNotAllowed)
	}))
	defer srv.Close()

	if got := remoteSize(context.Background(), srv.URL+"/file.iso"); got != 0 {
		t.Fatalf("remoteSize = %d, want 0 for a refused HEAD", got)
	}
}

func TestDiskFree(t *testing.T) {
	free, err := diskFree(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if free <= 0 {
		t.Fatalf("diskFree = %d, want a positive count", free)
	}
}

func TestCheckDownloadSpaceCountsPartialFile(t *testing.T) {
	dir := t.TempDir()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "1024")
	}))
	defer srv.Close()

	// Small file or a partial download that already exists: no warning.
	if err := checkDownloadSpace(context.Background(), dir, srv.URL, ""); err != nil {
		t.Fatalf("checkDownloadSpace = %v", err)
	}
	out := filepath.Join(dir, "file.iso")
	if err := os.WriteFile(out, make([]byte, 512), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := checkDownloadSpace(context.Background(), dir, srv.URL, "file.iso"); err != nil {
		t.Fatalf("checkDownloadSpace with a partial file = %v", err)
	}
}
