package main

import "testing"

func TestRun(t *testing.T) {
	Tests.RunT(t, run)
}

// TestLocate uses the 3×3 test grid rotated 90° and shifted by (+10, +10):
// node 6 at local (1, 1) must end up at (11, 11).
func TestLocate(t *testing.T) {
	local := [3]point{{1, 2}, {2, 0}, {0, 2}}
	fixed := [3]point{{12, 11}, {10, 10}, {12, 12}}
	if got, want := locate(local, fixed, point{1, 1}), (point{11, 11}); got != want {
		t.Errorf("locate = %v, want %v", got, want)
	}
}

func BenchmarkRun(b *testing.B) {
	for b.Loop() {
		run(Puzzle)
	}
}
