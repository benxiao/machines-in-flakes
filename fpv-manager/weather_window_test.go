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

func TestBetterWindow(t *testing.T) {
	good := func(when string, from, to int) WeatherDay { return WeatherDay{When: when, Good: flyWindow{from, to}} }
	for _, c := range []struct {
		name string
		days []WeatherDay
		want string
	}{
		{"clearly longer later", []WeatherDay{good("Sunday", 8, 11), good("Monday", 8, 17)}, "Better: Monday, 8am to 5pm"},
		{"longest wins", []WeatherDay{good("Friday", 8, 10), good("Sunday", 8, 13), good("Monday", 8, 17)}, "Better: Monday, 8am to 5pm"},
		{"only a little longer", []WeatherDay{good("Sunday", 8, 11), good("Monday", 8, 13)}, ""},
		{"first is longest", []WeatherDay{good("Sunday", 8, 17), good("Monday", 8, 11)}, ""},
		{"earlier short window doesn't count", []WeatherDay{good("Friday", 8, 9), good("Sunday", 8, 11)}, ""},
		{"with care", []WeatherDay{{When: "Today", Care: flyWindow{8, 10}}, {When: "Tomorrow", Care: flyWindow{8, 18}}}, "Better: Tomorrow, 8am to 6pm"},
		{"nothing", []WeatherDay{{When: "Today"}}, ""},
	} {
		p := WeatherPage{Days: c.days}
		p.pickNext()
		if p.NextBetter != c.want {
			t.Errorf("%s: got %q, want %q", c.name, p.NextBetter, c.want)
		}
	}
}
