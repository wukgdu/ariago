package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// reserveSpace is kept free so a download does not fill the disk.
const reserveSpace int64 = 64 << 20

// remoteSize asks the server for the download's size without fetching it.
// It returns 0 when the server does not say, so the caller skips the check.
func remoteSize(ctx context.Context, rawURL string) int64 {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, rawURL, nil)
	if err != nil {
		return 0
	}
	resp, err := (&http.Client{Timeout: 8 * time.Second}).Do(req)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 400 {
		return 0
	}
	return resp.ContentLength
}

// spaceError reports when a download of size will not fit in free bytes.
func spaceError(size, free int64) error {
	if size <= 0 || free <= 0 {
		return nil
	}
	if size > free-reserveSpace {
		return fmt.Errorf("磁盘空间不足：文件约 %s，目标目录剩余 %s", FormatBytes(size), FormatBytes(free))
	}
	return nil
}

// checkDownloadSpace warns when dir cannot hold the URL's file. It is
// best-effort: servers that do not report a size, and file systems that do
// not report free space, let the download start as before.
func checkDownloadSpace(ctx context.Context, dir, rawURL, out string) error {
	if dir == "" || rawURL == "" {
		return nil
	}
	size := remoteSize(ctx, rawURL)
	if size <= 0 {
		return nil
	}
	if out != "" {
		// A partial file already takes the space it has, so resuming
		// needs only the rest.
		if fi, err := os.Stat(filepath.Join(dir, out)); err == nil {
			size -= fi.Size()
		}
	}
	free, err := diskFree(dir)
	if err != nil {
		return nil
	}
	return spaceError(size, free)
}
