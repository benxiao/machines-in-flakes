package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"math"
	"net/http"
	"strconv"
	"time"
)

// ---- Weather ----

// Forecast location: Deer Park (Melbourne west), via Open-Meteo (free, no API
// key). With the timezone parameter, all timestamps come back in Melbourne
// local time: dates as "2006-01-02", hours as "2006-01-02T15:04".
const weatherURL = "https://api.open-meteo.com/v1/forecast" +
	"?latitude=-37.7741&longitude=144.7592" +
	"&daily=weather_code,temperature_2m_max,temperature_2m_min,precipitation_sum" +
	"&hourly=wind_speed_10m,wind_gusts_10m,wind_direction_10m,precipitation_probability" +
	"&forecast_days=7&timezone=Australia%2FMelbourne&wind_speed_unit=kmh"

func weatherFetch(rawURL string) ([]byte, error) {
	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "fpv-manager/1.0")
	c := &http.Client{Timeout: 15 * time.Second}
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Open-Meteo returned %s", resp.Status)
	}
	return io.ReadAll(resp.Body)
}

// wmoText maps Open-Meteo's WMO weather codes to short descriptions.
var wmoText = map[int]string{
	0:  "Clear",
	1:  "Mainly clear",
	2:  "Partly cloudy",
	3:  "Overcast",
	45: "Fog",
	48: "Freezing fog",
	51: "Light drizzle",
	53: "Drizzle",
	55: "Heavy drizzle",
	56: "Light freezing drizzle",
	57: "Freezing drizzle",
	61: "Light rain",
	63: "Rain",
	65: "Heavy rain",
	66: "Light freezing rain",
	67: "Freezing rain",
	71: "Light snow",
	73: "Snow",
	75: "Heavy snow",
	77: "Snow grains",
	80: "Light showers",
	81: "Showers",
	82: "Heavy showers",
	85: "Snow showers",
	86: "Heavy snow showers",
	95: "Thunderstorm",
	96: "Thunderstorm with hail",
	99: "Thunderstorm with heavy hail",
}

func wmoWeatherText(code int) string {
	if s, ok := wmoText[code]; ok {
		return s
	}
	return "Unknown conditions"
}

var compassDirs = [8]string{"N", "NE", "E", "SE", "S", "SW", "W", "NW"}

// windDirLabel turns a wind bearing in degrees into a compass point.
func windDirLabel(deg float64) string {
	deg = math.Mod(math.Mod(deg, 360)+360, 360)
	return compassDirs[int((deg+22.5)/45)%8]
}

func fval(xs []*float64, i int) float64 {
	if i < len(xs) && xs[i] != nil {
		return *xs[i]
	}
	return 0
}

func ival(xs []*int, i int) int {
	if i < len(xs) && xs[i] != nil {
		return *xs[i]
	}
	return 0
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

func windColor(kmh int) template.CSS {
	if kmh >= 35 {
		return "var(--bad-fill)"
	}
	if kmh >= 20 {
		return "var(--warn-fill)"
	}
	return "var(--ok-fill)"
}

// rainGuides are fixed threshold lines for the rain chart (35% and 65% rain chance).
var rainGuides = []ChartGuide{
	{TopPct: 35, Label: "65", Color: cssTint("bad", "55")},
	{TopPct: 65, Label: "35", Color: cssTint("warn", "55")},
}

// rawHr is one hour of the 8–17 flying window, for the Wind/Rain charts.
type rawHr struct{ hour, wind, gust, rain int }

func (a *App) handleWeather(w http.ResponseWriter, r *http.Request) {
	page := WeatherPage{ActiveTab: "weather"}

	body, err := weatherFetch(weatherURL)
	if err != nil {
		page.Error = "Could not fetch forecast: " + err.Error()
		render(w, "weather", page)
		return
	}

	var wx struct {
		Daily struct {
			Time        []string   `json:"time"`
			WeatherCode []*int     `json:"weather_code"`
			TempMax     []*float64 `json:"temperature_2m_max"`
			TempMin     []*float64 `json:"temperature_2m_min"`
			PrecipSum   []*float64 `json:"precipitation_sum"`
		} `json:"daily"`
		Hourly struct {
			Time    []string   `json:"time"`
			WindKmh []*float64 `json:"wind_speed_10m"`
			GustKmh []*float64 `json:"wind_gusts_10m"`
			WindDir []*float64 `json:"wind_direction_10m"`
			RainPct []*int     `json:"precipitation_probability"`
		} `json:"hourly"`
	}
	if err := json.Unmarshal(body, &wx); err != nil {
		page.Error = "Could not parse forecast"
		render(w, "weather", page)
		return
	}

	// Aggregate hourly wind/gust/rain into the 8–17 local-time flying window, per day
	type windAgg struct {
		maxWind, maxGust, maxRain int
		dir                       string
	}
	dayWind := map[string]windAgg{}
	dayRawHours := map[string][]rawHr{}
	for i, t := range wx.Hourly.Time {
		if len(t) < 13 {
			continue // want "2006-01-02T15:04"
		}
		hour, err := strconv.Atoi(t[11:13])
		if err != nil || hour < 8 || hour > 17 {
			continue
		}
		dateKey := t[:10]
		agg := dayWind[dateKey]
		wind := int(math.Round(fval(wx.Hourly.WindKmh, i)))
		gust := int(math.Round(fval(wx.Hourly.GustKmh, i)))
		if wind > agg.maxWind {
			agg.maxWind = wind
			agg.dir = windDirLabel(fval(wx.Hourly.WindDir, i))
		}
		if gust > agg.maxGust {
			agg.maxGust = gust
		}
		if rain := ival(wx.Hourly.RainPct, i); rain > agg.maxRain {
			agg.maxRain = rain
		}
		dayWind[dateKey] = agg
		dayRawHours[dateKey] = append(dayRawHours[dateKey], rawHr{hour, wind, gust, ival(wx.Hourly.RainPct, i)})
	}

	now := time.Now()
	todayKey := now.Format("2006-01-02")

	for i, dateKey := range wx.Daily.Time {
		if len(dateKey) < 10 {
			continue
		}
		dateKey = dateKey[:10]
		if dateKey == todayKey && now.Hour() > 17 {
			continue
		}
		t, err := time.Parse("2006-01-02", dateKey)
		if err != nil {
			continue
		}

		rainMaxStr := "—"
		if i < len(wx.Daily.PrecipSum) && wx.Daily.PrecipSum[i] != nil {
			rainMaxStr = fmt.Sprintf("%.0fmm", *wx.Daily.PrecipSum[i])
		}

		agg := dayWind[dateKey]
		wd := WeatherDay{
			Date:         t.Format("Mon 02 Jan"),
			RainChance:   agg.maxRain,
			RainMaxMm:    rainMaxStr,
			WindSpeedKmh: agg.maxWind,
			GustSpeedKmh: agg.maxGust,
			WindDir:      agg.dir,
			TempMax:      int(math.Round(fval(wx.Daily.TempMax, i))),
			TempMin:      int(math.Round(fval(wx.Daily.TempMin, i))),
			HasWind:      agg.maxWind > 0,
		}
		if i < len(wx.Daily.WeatherCode) && wx.Daily.WeatherCode[i] != nil {
			wd.ShortText = wmoWeatherText(*wx.Daily.WeatherCode[i])
		}
		rawHrs := dayRawHours[dateKey]
		fromHour := 0
		if dateKey == todayKey {
			fromHour = now.Hour()
		}
		wd.When = dayName(t, now)
		if wd.When == t.Format("Monday") {
			wd.Date = t.Format("2 Jan") // weekday is already in When
		}
		wd.Good = bestWindow(rawHrs, fromHour, "good")
		wd.Care = bestWindow(rawHrs, fromHour, "good", "caution")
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
				Rating:   flyRating(rh.wind, rh.gust, rh.rain),
				Past:     rh.hour < fromHour,
				Title:    fmt.Sprintf("%s: wind %d, gust %d km/h, rain %d%%", clock12(rh.hour), rh.wind, rh.gust, rh.rain),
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
			if topPct < 18 {
				continue // label would overlap the maximum
			}
			color := template.CSS("var(--line)")
			switch v {
			case 20:
				color = cssTint("warn", "50")
			case 35:
				color = cssTint("bad", "50")
			}
			wd.WindGuides = append(wd.WindGuides, ChartGuide{TopPct: topPct, Label: strconv.Itoa(v), Color: color})
		}

		wd.RainGuides = rainGuides

		page.Days = append(page.Days, wd)
	}

	page.pickNext()
	page.FetchedAt = now.Format("02 Jan 2006 15:04 MST")
	render(w, "weather", page)
}
