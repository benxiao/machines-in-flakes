package main

import "testing"

func TestBarPct(t *testing.T) {
	cases := [][3]int{{0, 10, 0}, {5, 0, 0}, {10, 10, 100}, {5, 10, 50}, {1, 100, 3}} // tiny values get a visible 3% sliver
	for _, c := range cases {
		if got := barPct(c[0], c[1]); got != c[2] {
			t.Errorf("barPct(%d,%d) = %d, want %d", c[0], c[1], got, c[2])
		}
	}
}
