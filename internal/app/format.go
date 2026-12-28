package app

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"
)

// FormatBytes renders a byte count in the largest suitable unit.
func FormatBytes(n int64) string {
	if n < 0 {
		return "—"
	}
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	units := []string{"KB", "MB", "GB", "TB", "PB"}
	v := float64(n)
	i := -1
	for v >= 1024 && i < len(units)-1 {
		v /= 1024
		i++
	}
	if v >= 100 {
		return fmt.Sprintf("%.0f %s", v, units[i])
	}
	if v >= 10 {
		return fmt.Sprintf("%.1f %s", v, units[i])
	}
	return fmt.Sprintf("%.2f %s", v, units[i])
}

// FormatSpeed renders a bytes-per-second rate.
func FormatSpeed(n int64) string {
	if n <= 0 {
		return "—"
	}
	return FormatBytes(n) + "/s"
}

// FormatETA renders the time left at the current speed.
func FormatETA(remaining, speed int64) string {
	if remaining <= 0 {
		return "—"
	}
	if speed <= 0 {
		return "计算中"
	}
	secs := remaining / speed
	if secs < 1 {
		return "< 1 秒"
	}
	return FormatDuration(secs)
}

// FormatDuration renders a number of seconds in Chinese.
func FormatDuration(secs int64) string {
	if secs < 0 {
		return "—"
	}
	switch {
	case secs < 60:
		return fmt.Sprintf("%d 秒", secs)
	case secs < 3600:
		return fmt.Sprintf("%d 分 %02d 秒", secs/60, secs%60)
	case secs < 86400:
		return fmt.Sprintf("%d 小时 %02d 分", secs/3600, (secs%3600)/60)
	default:
		return fmt.Sprintf("%d 天 %d 小时", secs/86400, (secs%86400)/3600)
	}
}

// FormatPercent renders a 0..1 fraction.
func FormatPercent(v float64) string {
	if v < 0 {
		return "0%"
	}
	if v >= 1 {
		return "100%"
	}
	if v*100 >= 10 {
		return fmt.Sprintf("%.1f%%", v*100)
	}
	return fmt.Sprintf("%.2f%%", v*100)
}

// ParseSize parses "0", "500K", "1.5M", "2G" into bytes.
func ParseSize(s string) (int64, error) {
	s = strings.TrimSpace(strings.ToUpper(s))
	if s == "" {
		return 0, nil
	}
	mult := float64(1)
	switch {
	case strings.HasSuffix(s, "K") || strings.HasSuffix(s, "KB"):
		mult = 1024
		s = strings.TrimSuffix(strings.TrimSuffix(s, "B"), "K")
	case strings.HasSuffix(s, "M") || strings.HasSuffix(s, "MB"):
		mult = 1024 * 1024
		s = strings.TrimSuffix(strings.TrimSuffix(s, "B"), "M")
	case strings.HasSuffix(s, "G") || strings.HasSuffix(s, "GB"):
		mult = 1024 * 1024 * 1024
		s = strings.TrimSuffix(strings.TrimSuffix(s, "B"), "G")
	case strings.HasSuffix(s, "T") || strings.HasSuffix(s, "TB"):
		mult = 1024 * 1024 * 1024 * 1024
		s = strings.TrimSuffix(strings.TrimSuffix(s, "B"), "T")
	default:
		s = strings.TrimSuffix(s, "B")
	}
	if strings.Contains(s, "_") {
		return 0, fmt.Errorf("无法识别的大小：%q", s)
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0, fmt.Errorf("无法识别的大小：%q", s)
	}
	scaled := v * mult
	if math.IsNaN(scaled) || math.IsInf(scaled, 0) || math.Round(scaled) >= float64(math.MaxInt64) {
		return 0, fmt.Errorf("大小超出范围：%q", s)
	}
	return int64(math.Round(scaled)), nil
}

// LimitString renders bytes per second for aria2, where 0 is unlimited.
func LimitString(n int64) string {
	if n <= 0 {
		return "0"
	}
	return strconv.FormatInt(n, 10)
}

// ShortPath replaces the home directory with ~.
func ShortPath(p string) string {
	home, err := os.UserHomeDir()
	if err == nil && home != "" {
		if p == home {
			return "~"
		}
		if strings.HasPrefix(p, home+string(os.PathSeparator)) {
			return "~" + p[len(home):]
		}
	}
	return p
}

// TimeAgo renders a timestamp for the history list.
func TimeAgo(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	now := time.Now()
	if t.After(now) {
		return t.Local().Format("2006-01-02")
	}
	d := now.Sub(t)
	switch {
	case d < time.Minute:
		return "刚刚"
	case d < time.Hour:
		return fmt.Sprintf("%d 分钟前", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%d 小时前", int(d.Hours()))
	case d < 30*24*time.Hour:
		return fmt.Sprintf("%d 天前", int(d.Hours()/24))
	default:
		return t.Local().Format("2006-01-02")
	}
}
