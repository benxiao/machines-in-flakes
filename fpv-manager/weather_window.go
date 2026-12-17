package main

import (
	"fmt"
	"time"
)

// flyWindow is a run of consecutive hours, [From, To) on the 24h clock.
type flyWindow struct{ From, To int }

func (w flyWindow) hours() int { return w.To - w.From }

// bestWindow returns the longest run of hours from fromHour on whose rating is
// in ok (the earliest one if equal).
func bestWindow(hrs []rawHr, fromHour int, ok ...string) flyWindow {
	var best, cur flyWindow
	for _, h := range hrs {
		match := false
		for _, r := range ok {
			match = match || flyRating(h.wind, h.gust, h.rain) == r
		}
		if h.hour < fromHour || !match {
			cur = flyWindow{}
			continue
		}
		if cur.hours() == 0 || cur.To != h.hour {
			cur = flyWindow{h.hour, h.hour}
		}
		cur.To = h.hour + 1
		if cur.hours() > best.hours() {
			best = cur
		}
	}
	return best
}

func clock12(h int) string {
	switch {
	case h == 12:
		return "12pm"
	case h > 12:
		return fmt.Sprintf("%dpm", h-12)
	}
	return fmt.Sprintf("%dam", h)
}

func (w flyWindow) String() string { return clock12(w.From) + " to " + clock12(w.To) }

// minWindow is the shortest window worth driving out for, in hours.
const minWindow = 2

func dayName(day, now time.Time) string {
	switch day.Format("2006-01-02") {
	case now.Format("2006-01-02"):
		return "Today"
	case now.AddDate(0, 0, 1).Format("2006-01-02"):
		return "Tomorrow"
	}
	return day.Format("Monday")
}

// pickNext fills in the headline: the soonest good window, else the soonest one
// that is at least flyable with care.
func (p *WeatherPage) pickNext() {
	for i, d := range p.Days {
		if d.Good.hours() >= minWindow {
			p.NextRating, p.NextTitle = "good", "Good to fly "+d.When+", "+d.Good.String()
			p.Days[i].Open = true
			return
		}
	}
	for i, d := range p.Days {
		if d.Care.hours() >= minWindow {
			p.NextRating, p.NextTitle = "caution", "Flyable with care "+d.When+", "+d.Care.String()
			p.Days[i].Open = true
			return
		}
	}
	p.NextRating, p.NextTitle = "bad", "No flyable window this week"
}
