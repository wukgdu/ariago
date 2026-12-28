package aria2

import (
	"strings"
	"testing"
)

// TestDaemonArgsConnectionLimits checks that the command line stays within
// what aria2 accepts: split is free, connections per server are 1-16, and
// min-split-size is 1M-1024M.
func TestDaemonArgsConnectionLimits(t *testing.T) {
	d := NewDaemon(DaemonConfig{
		Port:             6800,
		MaxConcurrent:    0,
		Split:            64,
		MaxConnPerServer: 64,
		MinSplitSize:     512 << 10,
		FileAllocation:   "none",
	})
	args := strings.Join(d.args(), " ")
	for _, want := range []string{
		"--split=64",
		"--max-connection-per-server=16",
		"--min-split-size=1048576",
	} {
		if !strings.Contains(args, want) {
			t.Errorf("args = %q, want %q", args, want)
		}
	}
}

func TestDaemonArgsOmitMinSplitWhenUnset(t *testing.T) {
	d := NewDaemon(DaemonConfig{Port: 6800, Split: 1, FileAllocation: "none"})
	if args := strings.Join(d.args(), " "); strings.Contains(args, "--min-split-size") {
		t.Fatalf("args = %q, want no --min-split-size", args)
	}
}

func TestDaemonArgsHideSecret(t *testing.T) {
	d := NewDaemon(DaemonConfig{Port: 6800, Secret: "topsecret", Split: 1, FileAllocation: "none"})
	if args := strings.Join(d.args(), " "); strings.Contains(args, "topsecret") || strings.Contains(args, "--rpc-secret") {
		t.Fatalf("args = %q, secret must not appear on the command line", args)
	}
}
