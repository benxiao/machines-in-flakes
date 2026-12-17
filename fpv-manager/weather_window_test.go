package main

import "testing"

func TestBestWindowAndHeadline(t *testing.T) {
	// 8 and 9 good, 10 bad (wind), 11-13 good, 14 caution, 15 good
	winds := []int{10, 10, 40, 10, 10, 10, 25, 10}
	var hrs []rawHr
	for i, w := range winds {
		hrs = append(hrs, rawHr{hour: 8 + i, wind: w})
	}
	if got := bestWindow(hrs, 0, "good"); got != (flyWindow{11, 14}) {
		t.Errorf("good: got %v", got)
	}
	if got := bestWindow(hrs, 0, "good", "caution"); got != (flyWindow{11, 16}) {
		t.Errorf("good or caution: got %v", got)
	}
	if got := bestWindow(hrs, 13, "good"); got != (flyWindow{13, 14}) {
		t.Errorf("hours already past must not count: got %v", got)
	}
	if got := (flyWindow{8, 12}).String(); got != "8am to 12pm" {
		t.Errorf("got %q", got)
	}

	p := WeatherPage{Days: []WeatherDay{
		{When: "Today", Care: flyWindow{8, 18}},
		{When: "Tomorrow", Good: flyWindow{8, 11}},
	}}
	p.pickNext()
	if p.NextTitle != "Good to fly Tomorrow, 8am to 11am" || !p.Days[1].Open {
		t.Errorf("a good window beats an earlier caution one: %q", p.NextTitle)
	}
}
