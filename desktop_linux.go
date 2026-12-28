//go:build linux

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ensureDesktopEntry gives a build run outside a package a desktop entry
// and an icon, which Wayland compositors use for the taskbar and title bar:
// they take a window's icon from its app id's .desktop file, not from
// gtk_window_set_icon.
func ensureDesktopEntry(icon []byte) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	if strings.HasPrefix(exe, filepath.Clean(os.TempDir())+string(os.PathSeparator)) {
		// go run builds under the temporary directory: an entry pointing
		// there would break as soon as it exits.
		return nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		data = filepath.Join(home, ".local", "share")
	}
	apps := filepath.Join(data, "applications")
	userEntry := filepath.Join(apps, "ariago.desktop")
	installedEntry := "/usr/share/applications/ariago.desktop"
	if _, err := os.Stat(installedEntry); err == nil {
		// A package installed the app: its entry is authoritative. Remove
		// the one a build run added, which would shadow it.
		if old, err := os.ReadFile(userEntry); err == nil &&
			strings.Contains(string(old), "Comment=A clean, native download manager for aria2") {
			_ = os.Remove(userEntry)
		}
		return nil
	}

	iconDir := filepath.Join(data, "icons", "hicolor", "512x512", "apps")
	if err := os.MkdirAll(iconDir, 0o755); err != nil {
		return err
	}
	iconPath := filepath.Join(iconDir, "ariago.png")
	if old, err := os.ReadFile(iconPath); err != nil || len(old) != len(icon) {
		if err := os.WriteFile(iconPath, icon, 0o644); err != nil {
			return err
		}
	}
	smallDir := filepath.Join(data, "icons", "hicolor", "256x256", "apps")
	if err := os.MkdirAll(smallDir, 0o755); err != nil {
		return err
	}
	smallPath := filepath.Join(smallDir, "ariago.png")
	if old, err := os.ReadFile(smallPath); err != nil || len(old) != len(icon) {
		if err := os.WriteFile(smallPath, icon, 0o644); err != nil {
			return err
		}
	}

	entry := fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=AriaGo
Comment=A clean, native download manager for aria2
Exec=%s %%F
Icon=ariago
Categories=Network;Utility;
Terminal=false
StartupWMClass=ariago
MimeType=application/metalink4+xml;application/metalink+xml;
`, desktopExec(exe))
	if old, err := os.ReadFile(userEntry); err == nil {
		if string(old) == entry {
			return nil
		}
		if !strings.Contains(string(old), "Name=AriaGo") {
			return nil
		}
	}
	if err := os.MkdirAll(apps, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(userEntry, []byte(entry), 0o644); err != nil {
		return err
	}
	// Refresh the desktop and icon caches in the background; KDE picks up
	// the entry for the next window, and the next launch has its icon.
	go func() {
		for _, bin := range [][]string{
			{"update-desktop-database", apps},
			{"kbuildsycoca6", "--noincremental"},
		} {
			if p, err := exec.LookPath(bin[0]); err == nil {
				_ = exec.Command(p, bin[1:]...).Run()
			}
		}
	}()
	return nil
}

func desktopExec(path string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range path {
		switch r {
		case '\\':
			// One layer for the desktop entry string, one for Exec quoting.
			b.WriteString(`\\\\`)
		case '"', '`', '$':
			b.WriteByte('\\')
			b.WriteRune(r)
		case '%':
			b.WriteString("%%")
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
