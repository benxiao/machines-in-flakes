package main

import "testing"

func TestFlyRating(t *testing.T) {
	cases := []struct {
		wind, gust, rain int
		want             string
	}{
		{10, 20, 10, "good"},
		{20, 30, 35, "good"}, // thresholds are exclusive
		{21, 0, 0, "caution"},
		{0, 31, 0, "caution"},
		{0, 0, 36, "caution"},
		{36, 0, 0, "bad"},
		{0, 51, 0, "bad"},
		{0, 0, 66, "bad"},
	}
	for _, c := range cases {
		if got := flyRating(c.wind, c.gust, c.rain); got != c.want {
			t.Errorf("flyRating(%d,%d,%d) = %s, want %s", c.wind, c.gust, c.rain, got, c.want)
		}
	}
}

func TestWindColor(t *testing.T) {
	if windColor(19) != "#3fb950" || windColor(20) != "#d29922" || windColor(35) != "#f85149" {
		t.Error("windColor thresholds changed")
	}
}
