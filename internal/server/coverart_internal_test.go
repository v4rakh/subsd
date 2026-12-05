package server

import "testing"

func TestCoverArtSize(t *testing.T) {
	for in, want := range map[int]int{-5: 64, 64: 64, 65: 150, 300: 300, 301: 600, 1 << 30: 1200} {
		if got := coverArtSize(in); got != want {
			t.Errorf("coverArtSize(%d) = %d, want %d", in, got, want)
		}
	}
}
