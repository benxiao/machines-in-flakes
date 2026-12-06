package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

// ---- Weather ----

const (
	bomDailyURL  = "https://api.weather.bom.gov.au/v1/locations/r1r0fup/forecasts/daily"
	bomHourlyURL = "https://api.weather.bom.gov.au/v1/locations/r1r0fu/forecasts/hourly"
)

func bomFetch(rawURL string) ([]byte, error) {
	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "fpv-manager/1.0")
	c := &http.Client{Timeout: 10 * time.Second}
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

func flyRating(windKmh, gustKmh, rainChance int) string {
	if windKmh > 35 || gustKmh > 50 || rainChance > 65 {
		return "bad"
	}
	if windKmh > 20 || gustKmh > 30 || rainChance > 35 {
		return "caution"
	}
	return "good"
}

func windColor(kmh int) string {
	if kmh >= 35 {
		return "#f85149"
	}
	if kmh >= 20 {
		return "#d29922"
	}
	return "#3fb950"
}

// rainGuides are fixed threshold lines for the rain chart (35% and 65% rain chance).
var rainGuides = []ChartGuide{
	{TopPct: 35, Label: "65", Color: "rgba(248,81,73,0.55)"},
	{TopPct: 65, Label: "35", Color: "rgba(210,153,34,0.55)"},
}

func (a *App) handleWeather(w http.ResponseWriter, r *http.Request) {
	page := WeatherPage{ActiveTab: "weather"}

	// Fetch both in parallel via goroutines
	type result struct {
		data []byte
		err  error
	}
	dailyCh := make(chan result, 1)
	hourlyCh := make(chan result, 1)
	go func() { b, err := bomFetch(bomDailyURL); dailyCh <- result{b, err} }()
	go func() { b, err := bomFetch(bomHourlyURL); hourlyCh <- result{b, err} }()
	dailyRes := <-dailyCh
	hourlyRes := <-hourlyCh

	if dailyRes.err != nil {
		page.Error = "Could not fetch forecast: " + dailyRes.err.Error()
		render(w, "weather", page)
		return
	}

	// Parse daily
	var daily struct {
		Data []struct {
			Date         string `json:"date"`
			TempMax      *int   `json:"temp_max"`
			TempMin      *int   `json:"temp_min"`
			ShortText    string `json:"short_text"`
			ExtendedText string `json:"extended_text"`
			IconDesc     string `json:"icon_descriptor"`
			Rain         struct {
				Chance int `json:"chance"`
				Amount struct {
					Max *float64 `json:"max"`
				} `json:"amount"`
			} `json:"rain"`
		} `json:"data"`
	}
	if err := json.Unmarshal(dailyRes.data, &daily); err != nil {
		page.Error = "Could not parse daily forecast"
		render(w, "weather", page)
		return
	}

	// Parse hourly — group by local date (AEST = UTC+10)
	aest := time.FixedZone("AEST", 10*60*60)
	type windAgg struct {
		maxWind int
		maxGust int
		maxRain int
		dir     string
	}
	dayWind := map[string]windAgg{}

	type rawHr struct{ hour, wind, gust, rain int }
	dayRawHours := map[string][]rawHr{}

	if hourlyRes.err == nil {
		var hourly struct {
			Data []struct {
				Time string `json:"time"`
				Rain struct {
					Chance int `json:"chance"`
				} `json:"rain"`
				Wind struct {
					SpeedKmh int    `json:"speed_kilometre"`
					GustKmh  int    `json:"gust_speed_kilometre"`
					Dir      string `json:"direction"`
				} `json:"wind"`
			} `json:"data"`
		}
		if json.Unmarshal(hourlyRes.data, &hourly) == nil {
			for _, h := range hourly.Data {
				t, err := time.Parse(time.RFC3339, h.Time)
				if err != nil {
					continue
				}
				tLocal := t.In(aest)
				dateKey := tLocal.Format("2006-01-02")

				if hr := tLocal.Hour(); hr >= 8 && hr <= 17 {
					agg := dayWind[dateKey]
					if h.Wind.SpeedKmh > agg.maxWind {
						agg.maxWind = h.Wind.SpeedKmh
						agg.dir = h.Wind.Dir
					}
					if h.Wind.GustKmh > agg.maxGust {
						agg.maxGust = h.Wind.GustKmh
					}
					if h.Rain.Chance > agg.maxRain {
						agg.maxRain = h.Rain.Chance
					}
					dayWind[dateKey] = agg
					dayRawHours[dateKey] = append(dayRawHours[dateKey], rawHr{hr, h.Wind.SpeedKmh, h.Wind.GustKmh, h.Rain.Chance})
				}
			}
		}
	}

	now := time.Now().In(aest)
	todayKey := now.Format("2006-01-02")

	for _, d := range daily.Data {
		t, _ := time.Parse(time.RFC3339, d.Date)
		tLocal := t.In(aest)
		dateKey := tLocal.Format("2006-01-02")
		if dateKey == todayKey && now.Hour() > 17 {
			continue
		}

		rainMaxStr := "—"
		if d.Rain.Amount.Max != nil {
			rainMaxStr = fmt.Sprintf("%.0fmm", *d.Rain.Amount.Max)
		}

		tempMax, tempMin := 0, 0
		if d.TempMax != nil {
			tempMax = *d.TempMax
		}
		if d.TempMin != nil {
			tempMin = *d.TempMin
		}

		agg := dayWind[dateKey]
		wd := WeatherDay{
			Date:         tLocal.Format("Mon 02 Jan"),
			RainChance:   agg.maxRain,
			RainMaxMm:    rainMaxStr,
			WindSpeedKmh: agg.maxWind,
			GustSpeedKmh: agg.maxGust,
			WindDir:      agg.dir,
			TempMax:      tempMax,
			TempMin:      tempMin,
			ShortText:    d.ShortText,
			ExtendedText: d.ExtendedText,
			IconDesc:     d.IconDesc,
			HasWind:      agg.maxWind > 0,
		}
		wd.FlyRating = flyRating(agg.maxWind, agg.maxGust, agg.maxRain)
		rawHrs := dayRawHours[dateKey]
		maxPeak := 1 // start at 1 to avoid division by zero
		for _, rh := range rawHrs {
			maxPeak = max(maxPeak, rh.wind, rh.gust)
		}

		// Ceiling is 20% above peak, rounded up to nearest 5
		ceiling := max(((maxPeak*6/5)+4)/5*5, 5)

		for _, rh := range rawHrs {
			wd.DayHours = append(wd.DayHours, DayHour{
				Label:    strconv.Itoa(rh.hour),
				WindBarH: rh.wind * 100 / ceiling,
				GustBarH: rh.gust * 100 / ceiling,
				RainBarH: rh.rain,
				WindFill: windColor(rh.wind),
			})
		}

		wd.WindMaxLabel = strconv.Itoa(ceiling)
		step := 10
		if ceiling <= 15 {
			step = 5
		} else if ceiling > 50 {
			step = 15
		}
		for v := step; v < ceiling; v += step {
			topPct := 100 - v*100/ceiling
			color := "rgba(255,255,255,0.07)"
			switch v {
			case 20:
				color = "rgba(210,153,34,0.5)"
			case 35:
				color = "rgba(248,81,73,0.5)"
			}
			wd.WindGuides = append(wd.WindGuides, ChartGuide{TopPct: topPct, Label: strconv.Itoa(v), Color: color})
		}

		wd.RainGuides = rainGuides

		page.Days = append(page.Days, wd)
	}

	page.FetchedAt = time.Now().In(aest).Format("02 Jan 2006 15:04 AEST")
	render(w, "weather", page)
}
