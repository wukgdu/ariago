package app

import "testing"

func TestPieceBitsTrimsToRealCount(t *testing.T) {
	task := &Task{Status: "complete", NumPieces: 12, Bitfield: "fff0"}
	bits, n, approximate := pieceBits(task)
	if n != 12 || len(bits) != 12 || approximate {
		t.Fatalf("n=%d len=%d approximate=%v", n, len(bits), approximate)
	}
	for i, b := range bits {
		if !b {
			t.Fatalf("bit %d is false for a completed task", i)
		}
	}

	partial := &Task{Status: "active", NumPieces: 100, Bitfield: "f0", Total: 100, Completed: 4}
	bits, n, approximate = pieceBits(partial)
	if n != 100 || len(bits) != 100 || !approximate {
		t.Fatalf("partial: n=%d len=%d approximate=%v", n, len(bits), approximate)
	}
	done := 0
	for _, b := range bits {
		if b {
			done++
		}
	}
	if done != 4 {
		t.Fatalf("done=%d, want 4", done)
	}
}

func TestSegmentShape(t *testing.T) {
	cases := []struct {
		n, cols, rows int
		exact         bool
	}{
		{32, 16, 2, true},
		{12, 12, 1, true},
		{104, 26, 4, true},
		{100, 20, 5, true},
		{128, 26, 5, false},
	}
	for _, c := range cases {
		cols, rows, exact := segmentShape(c.n, 26, 5)
		if cols != c.cols || rows != c.rows || exact != c.exact {
			t.Errorf("segmentShape(%d) = %d,%d,%v want %d,%d,%v", c.n, cols, rows, exact, c.cols, c.rows, c.exact)
		}
	}
}
