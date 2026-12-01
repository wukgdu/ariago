package app

import "testing"

func TestPollInterval(t *testing.T) {
	active := Snapshot{Tasks: []*Task{{Status: "active"}, {Status: "complete"}}}
	if got := pollInterval(active); got != pollActiveInterval {
		t.Fatalf("active interval = %v, want %v", got, pollActiveInterval)
	}
	idle := Snapshot{Tasks: []*Task{{Status: "waiting"}, {Status: "complete"}, {Status: "paused"}}}
	if got := pollInterval(idle); got != pollIdleInterval {
		t.Fatalf("idle interval = %v, want %v", got, pollIdleInterval)
	}
}
