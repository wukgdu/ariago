package app

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestFormat(t *testing.T) {
	cases := map[int64]string{
		0:                      "0 B",
		1023:                   "1023 B",
		1024:                   "1.00 KB",
		1024 * 1024:            "1.00 MB",
		5 * 1024 * 1024 * 1024: "5.00 GB",
	}
	for in, want := range cases {
		if got := FormatBytes(in); got != want {
			t.Errorf("FormatBytes(%d) = %q, want %q", in, got, want)
		}
	}
	if got := FormatETA(100, 10); got != "10 秒" {
		t.Errorf("ETA = %q", got)
	}
	if got := FormatETA(100, 0); got != "计算中" {
		t.Errorf("ETA without speed = %q", got)
	}
}

func TestParseSize(t *testing.T) {
	cases := map[string]int64{
		"":     0,
		"0":    0,
		"1K":   1024,
		"1.5M": 1572864,
		"2G":   2147483648,
	}
	for in, want := range cases {
		got, err := ParseSize(in)
		if err != nil {
			t.Errorf("ParseSize(%q): %v", in, err)
			continue
		}
		if got != want {
			t.Errorf("ParseSize(%q) = %d, want %d", in, got, want)
		}
	}
	for _, bad := range []string{"abc", "NaN", "Inf", "-Inf", "1e30", "1_000"} {
		if _, err := ParseSize(bad); err == nil {
			t.Errorf("ParseSize(%q) should fail", bad)
		}
	}
}

func TestParseURLs(t *testing.T) {
	urls, err := parseURLs("https://example.com/a.zip\n\n# comment\nftp://example.com/b.iso\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(urls) != 2 {
		t.Fatalf("got %d urls: %v", len(urls), urls)
	}
	for _, bad := range []string{
		"magnet:?xt=urn:btih:abc",
		"https://example.com/file.torrent",
		"not a url",
		"file:///etc/passwd",
	} {
		if _, err := parseURLs(bad); err == nil {
			t.Errorf("parseURLs(%q) should fail", bad)
		}
	}
}

func TestParseBitfield(t *testing.T) {
	bits := parseBitfield("c0")
	if len(bits) != 8 {
		t.Fatalf("len = %d", len(bits))
	}
	want := []bool{true, true, false, false, false, false, false, false}
	for i := range want {
		if bits[i] != want[i] {
			t.Fatalf("bit %d = %v, want %v", i, bits[i], want[i])
		}
	}
	if parseBitfield("zz") != nil {
		t.Fatal("invalid bitfield should be nil")
	}
}

func TestShorten(t *testing.T) {
	if got := shorten("abcdef", 3); got != "abc…" {
		t.Fatalf("shorten = %q", got)
	}
	if got := shorten("ab", 3); got != "ab" {
		t.Fatalf("shorten = %q", got)
	}
}

func TestSortLabels(t *testing.T) {
	if sortModeOf("按名称") != SortName {
		t.Fatal("sort label mapping")
	}
	if sortModeOf("unknown") != SortDefault {
		t.Fatal("unknown sort label")
	}
}

func TestSubtitleDoesNotPanic(t *testing.T) {
	a := &App{cfg: DefaultConfig(t.TempDir(), t.TempDir(), t.TempDir())}
	task := &Task{Name: "a.zip", Status: "error", ErrorCode: 19}
	if got := a.subtitle(task); !strings.Contains(got, "域名解析失败") {
		t.Fatalf("subtitle = %q", got)
	}
}

func TestTimeAgoFutureUsesDate(t *testing.T) {
	future := time.Now().Add(2 * time.Hour)
	if got := TimeAgo(future); got == "刚刚" {
		t.Fatal("future time should not render as 刚刚")
	}
}

func TestLocalPathFileURL(t *testing.T) {
	if got := localPath("file:///tmp/a%20b.metalink"); got != filepath.FromSlash("/tmp/a b.metalink") {
		t.Fatalf("localPath escaped path = %q", got)
	}
	if got := localPath("file://server/share/a.metalink"); !strings.HasPrefix(got, filepath.FromSlash("//server/share/")) {
		t.Fatalf("localPath host path = %q", got)
	}
	if got := localPath("https://example.com/a"); got != "https://example.com/a" {
		t.Fatalf("localPath URL changed = %q", got)
	}
}
