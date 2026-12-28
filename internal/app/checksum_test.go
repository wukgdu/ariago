package app

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wukgdu/ariago/internal/aria2"
)

func TestNormalizeChecksum(t *testing.T) {
	want := strings.Repeat("ab", 32)
	for _, in := range []string{
		strings.Repeat("AB", 32),
		"sha256:" + want,
		"SHA256 (file.iso) = " + want,
		"0x" + want,
		want + "  file.iso",
	} {
		if got := normalizeChecksum(in); got != want {
			t.Errorf("normalizeChecksum(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestHashFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hello.txt")
	if err := os.WriteFile(path, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	const want = "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"
	got, err := hashFile(path, "SHA-256")
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("SHA-256 = %q, want %q", got, want)
	}
	md5sum, err := hashFile(path, "MD5")
	if err != nil || len(md5sum) != 32 {
		t.Fatalf("MD5 = %q, %v", md5sum, err)
	}
	if _, err := hashFile(path, "SHA-999"); err == nil {
		t.Fatal("unsupported algorithm should fail")
	}
}

func TestAverageSpeedAndFinish(t *testing.T) {
	now := time.Now()
	task := &Task{Total: 1000, AddedAt: now.Add(-10 * time.Second), FinishedAt: now}
	if got := task.AverageSpeed(); got != 100 {
		t.Fatalf("average = %d B/s, want 100", got)
	}
	if task.FinishedTime() == "—" {
		t.Fatal("finished time missing")
	}
	zero := &Task{}
	if zero.AverageSpeed() != 0 || zero.FinishedTime() != "—" {
		t.Fatal("zero task should have no average or finish time")
	}
	huge := &Task{Total: math.MaxInt64, AddedAt: now.Add(-time.Microsecond), FinishedAt: now}
	if got := huge.AverageSpeed(); got != math.MaxInt64 {
		t.Fatalf("huge average = %d, want clamp to MaxInt64", got)
	}
}

func TestVerifyChecksumNilTask(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	a.VerifyChecksum(nil)
}

func TestDeleteTaskFiles(t *testing.T) {
	dir := t.TempDir()
	outside := t.TempDir()
	inside := filepath.Join(dir, "file.bin")
	out := filepath.Join(outside, "keep.bin")
	for _, p := range []string{inside, inside + ".aria2", out} {
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	task := &Task{Dir: dir, Files: []aria2.File{{Path: inside}, {Path: out}}}
	if err := deleteTaskFiles(task); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{inside, inside + ".aria2"} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Errorf("%s should be gone", p)
		}
	}
	if _, err := os.Stat(out); err != nil {
		t.Fatalf("file outside the task directory was deleted: %v", err)
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("download directory itself was deleted: %v", err)
	}
	link := filepath.Join(dir, "link.bin")
	if err := os.Symlink(out, link); err != nil {
		t.Fatal(err)
	}
	task = &Task{Dir: dir, Files: []aria2.File{{Path: link}, {Path: dir}}}
	if err := deleteTaskFiles(task); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(out); err != nil {
		t.Fatalf("symlink target outside the task directory was deleted: %v", err)
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("download directory itself was deleted: %v", err)
	}
}

func TestLoadHistoryBacksUpCorruptFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.json")
	if err := os.WriteFile(path, []byte("{bad"), 0o600); err != nil {
		t.Fatal(err)
	}
	h := LoadHistory(path, 500)
	h.Record(HistoryEntry{GID: "g", Name: "file.iso", Status: "complete"})
	bad, err := os.ReadFile(path + ".bad")
	if err != nil || string(bad) != "{bad" {
		t.Fatalf("backup = %q, %v", bad, err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) == "{bad" {
		t.Fatalf("history was not replaced after backup: %q, %v", data, err)
	}
}

func TestVerifyChecksumInvalidatesStaleRun(t *testing.T) {
	cfg := DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())
	a := New(cfg, "")
	st := a.checksumState("g")
	st.Seq = 4
	st.Computing = true
	st.HasResult = true
	st.AlgoSig.Set("BAD")
	a.VerifyChecksum(&Task{GID: "g", Status: "complete"})
	if st.Seq != 5 || st.Computing || st.HasResult || st.Err == "" {
		t.Fatalf("state = seq %d computing %v result %v err %q", st.Seq, st.Computing, st.HasResult, st.Err)
	}
}

func TestHistoryTrimKeepsNewestByFinishedAt(t *testing.T) {
	now := time.Now()
	h := &History{limit: 2, byGID: map[string]int{}}
	h.entries = []HistoryEntry{
		{GID: "new", FinishedAt: now},
		{GID: "old", FinishedAt: now.Add(-time.Hour)},
		{GID: "mid", FinishedAt: now.Add(-time.Minute)},
	}
	h.reindex()
	h.trim()
	got := h.Entries()
	if len(got) != 2 || got[0].GID != "new" || got[1].GID != "mid" {
		t.Fatalf("entries = %+v, want newest two", got)
	}
}

func TestHistorySaveOwnerOnly(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.json")
	h := LoadHistory(path, 500)
	h.Record(HistoryEntry{GID: "g", Name: "file.iso", Status: "complete"})
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0o600 {
		t.Fatalf("history mode = %o, want 600", st.Mode().Perm())
	}
}

func TestDeleteTaskFilesSkipsEscapingControlLink(t *testing.T) {
	dir := t.TempDir()
	outside := t.TempDir()
	outFile := filepath.Join(outside, "keep.txt")
	if err := os.WriteFile(outFile, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "file.bin.aria2")
	if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}
	task := &Task{Dir: dir, Files: []aria2.File{{Path: filepath.Join(dir, "file.bin")}}}
	if err := deleteTaskFiles(task); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(link); err != nil {
		t.Fatalf("symlink pointing outside should be left untouched: %v", err)
	}
	if _, err := os.Stat(outFile); err != nil {
		t.Fatalf("outside file was affected: %v", err)
	}
}
