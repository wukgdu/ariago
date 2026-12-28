package app

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"os"
	"strings"

	"github.com/egoist/mygo/ui"
)

// Checksum algorithms offered in the detail pane.
var checksumAlgorithms = []struct {
	Label string
	Size  int // bytes
	New   func() hash.Hash
}{
	{"SHA-256", sha256.Size, sha256.New},
	{"SHA-512", sha512.Size, sha512.New},
	{"MD5", md5.Size, md5.New},
	{"SHA-1", sha1.Size, sha1.New},
}

func checksumAlgorithm(label string) (size int, newHash func() hash.Hash, ok bool) {
	for _, a := range checksumAlgorithms {
		if a.Label == label {
			return a.Size, a.New, true
		}
	}
	return 0, nil, false
}

// normalizeChecksum extracts the hex digest from what a user pastes:
// "sha256:…", "SHA256 (file) = …", spaces and uppercase are accepted.
func normalizeChecksum(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if i := strings.LastIndex(s, "="); i >= 0 {
		s = s[i+1:]
	}
	if i := strings.LastIndex(s, ":"); i >= 0 {
		s = s[i+1:]
	}
	s = strings.TrimSpace(strings.TrimPrefix(s, "0x"))
	if i := strings.IndexAny(s, " \t"); i >= 0 {
		s = s[:i]
	}
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9', r >= 'a' && r <= 'f':
			b.WriteRune(r)
		}
	}
	return b.String()
}

func hashFile(path, label string) (string, error) {
	size, newHash, ok := checksumAlgorithm(label)
	if !ok {
		return "", fmt.Errorf("不支持的校验算法：%s", label)
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := newHash()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	sum := hex.EncodeToString(h.Sum(nil))
	if len(sum) != size*2 {
		return "", fmt.Errorf("校验值长度异常")
	}
	return sum, nil
}

// checksumState returns the checksum panel state for a task, creating it
// with SHA-256 the first time.
func (a *App) checksumState(gid string) *ChecksumState {
	if a.checks == nil {
		a.checks = map[string]*ChecksumState{}
	}
	st := a.checks[gid]
	if st == nil {
		st = &ChecksumState{Algo: "SHA-256", AlgoSig: ui.NewSignal("SHA-256"), ExpectedSig: ui.NewSignal("")}
		a.checks[gid] = st
	}
	return st
}

// VerifyChecksum hashes the task's first file in the background and
// compares it with the value in the checksum panel.
func (a *App) VerifyChecksum(t *Task) {
	if t == nil {
		return
	}
	st := a.checksumState(t.GID)
	st.Algo = st.AlgoSig.Peek()
	st.Expected = st.ExpectedSig.Peek()
	defer a.bumpChecksums()
	// A new attempt always supersedes any hash still being computed, even
	// if validation fails before a new job starts.
	st.Seq++
	seq := st.Seq
	st.Computing = false
	st.HasResult = false
	st.Compared = false
	st.Match = false
	st.Err = ""
	size, _, ok := checksumAlgorithm(st.Algo)
	if !ok {
		st.Err = "不支持的校验算法"
		return
	}
	expected := normalizeChecksum(st.Expected)
	if expected != "" && len(expected) != size*2 {
		st.Err = fmt.Sprintf("%s 校验值应为 %d 位十六进制", st.Algo, size*2)
		return
	}
	path := t.PrimaryFile()
	if path == "" {
		st.Err = "找不到文件路径"
		return
	}
	if _, err := os.Stat(path); err != nil {
		st.Err = "无法读取文件：" + err.Error()
		return
	}

	st.Computing = true
	label := st.Algo
	go func() {
		sum, err := hashFile(path, label)
		a.uiUpdate(func() {
			if st.Seq != seq {
				return
			}
			st.Computing = false
			if err != nil {
				st.Err = "计算失败：" + err.Error()
				a.bumpChecksums()
				return
			}
			st.Computed = sum
			st.HasResult = true
			if expected != "" {
				st.Compared = true
				st.Match = strings.EqualFold(sum, expected)
			}
			a.bumpChecksums()
		})
	}()
}
