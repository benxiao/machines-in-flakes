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
	if windColor(19) != "var(--ok-fill)" || windColor(20) != "var(--warn-fill)" || windColor(35) != "var(--bad-fill)" {
		t.Error("windColor thresholds changed")
	}
}

func TestWindDirLabel(t *testing.T) {
	cases := []struct {
		deg  float64
		want string
	}{
		{0, "N"},
		{22, "N"},
		{23, "NE"},
		{90, "E"},
		{180, "S"},
		{270, "W"},
		{315, "NW"},
		{359, "N"},
		{360, "N"},
		{-45, "NW"},
	}
	for _, c := range cases {
		if got := windDirLabel(c.deg); got != c.want {
			t.Errorf("windDirLabel(%g) = %s, want %s", c.deg, got, c.want)
		}
	}
}

func TestWmoWeatherText(t *testing.T) {
	if got := wmoWeatherText(0); got != "Clear" {
		t.Errorf("code 0 = %s", got)
	}
	if got := wmoWeatherText(61); got != "Light rain" {
		t.Errorf("code 61 = %s", got)
	}
	if got := wmoWeatherText(200); got != "Unknown conditions" {
		t.Errorf("unknown code = %s", got)
	}
}
