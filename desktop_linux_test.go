//go:build linux

package main

import "testing"

func TestDesktopExecEscaping(t *testing.T) {
	got := desktopExec(`/tmp/100% done\app$`)
	want := `"/tmp/100%% done\\\\app\$"`
	if got != want {
		t.Fatalf("desktopExec = %s, want %s", got, want)
	}
}
