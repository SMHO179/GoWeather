// Package output renders weather data as styled terminal output or JSON.
package output

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"strings"
	"time"

	"github.com/SMHO179/GoWeather/internal/geocoding"
	"github.com/SMHO179/GoWeather/internal/weather"
)

const (
	reset      = "\x1b[0m"
	bold       = "\x1b[1m"
	dim        = "\x1b[2m"
	cyan       = "\x1b[36m"
	yellow     = "\x1b[33m"
	lineWidth  = 48
	wideWidth  = 64
	labelWidth = 14
)

var colorEnabled = true

// SetColor toggles ANSI styling globally.
func SetColor(enabled bool) {
	colorEnabled = enabled
}

func paint(s string, codes ...string) string {
	if !colorEnabled || len(codes) == 0 {
		return s
	}
	return strings.Join(codes, "") + s + reset
}

func padRight(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return s + strings.Repeat(" ", width-len(s))
}

func unitsOf(units string) (temp, wind, precip string) {
	if strings.EqualFold(units, "imperial") {
		return "°F", "mph", "in"
	}
	return "°C", "km/h", "mm"
}

// Current prints the current conditions.
func Current(w io.Writer, loc geocoding.Result, data *weather.Response, units string) {
	temp, wind, precip := unitsOf(units)
	icon, desc := weather.Condition(data.Current.WeatherCode)
	c := data.Current

	row := func(label, value string) {
		fmt.Fprintf(w, "  %s %s\n", paint(padRight(label, labelWidth), dim), value)
	}

	fmt.Fprintln(w)
	fmt.Fprintf(w, "  %s %s\n", icon, paint("Current weather", bold, cyan))
	fmt.Fprintf(w, "  %s\n", paint(loc.Label(), dim))
	fmt.Fprintf(w, "  %s\n\n", paint(strings.Repeat("─", lineWidth), dim))

	row("Temperature", fmt.Sprintf("%s  %s %s", paint(fmt.Sprintf("%.1f%s", c.Temperature2M, temp), bold, yellow), icon, desc))
	row("Feels like", fmt.Sprintf("%.1f%s", c.ApparentTemperature, temp))
	row("Humidity", fmt.Sprintf("%d%%", c.RelativeHumidity2M))
	row("Wind", fmt.Sprintf("%.0f %s %s", c.WindSpeed10M, wind, weather.Compass(c.WindDirection10M)))
	row("Pressure", fmt.Sprintf("%.0f hPa", c.SurfacePressure))
	row("Precipitation", fmt.Sprintf("%.1f %s", c.Precipitation, precip))
	row("Updated", c.Time+" ("+data.Timezone+")")
	fmt.Fprintln(w)
}

// Forecast prints the daily forecast.
func Forecast(w io.Writer, loc geocoding.Result, data *weather.Response, units string) {
	temp, _, _ := unitsOf(units)
	days := len(data.Daily.Time)

	fmt.Fprintln(w)
	fmt.Fprintf(w, "  %s\n", paint(fmt.Sprintf("%d-day forecast · %s", days, loc.Label()), bold, cyan))
	fmt.Fprintf(w, "  %s\n\n", paint(strings.Repeat("─", wideWidth), dim))

	for i, date := range data.Daily.Time {
		if i >= len(data.Daily.WeatherCode) || i >= len(data.Daily.Temperature2MMax) || i >= len(data.Daily.Temperature2MMin) {
			break
		}
		icon, desc := weather.Condition(data.Daily.WeatherCode[i])
		high := formatTemp(data.Daily.Temperature2MMax[i], temp)
		low := formatTemp(data.Daily.Temperature2MMin[i], temp)
		sunrise, sunset := "", ""
		if i < len(data.Daily.Sunrise) {
			sunrise = timePart(data.Daily.Sunrise[i])
		}
		if i < len(data.Daily.Sunset) {
			sunset = timePart(data.Daily.Sunset[i])
		}
		fmt.Fprintf(w, "  %-12s %s  %-16s %6s / %-6s  🌅 %s  🌇 %s\n",
			formatDay(date), icon, desc, high, low, sunrise, sunset)
	}
	fmt.Fprintln(w)
}

// JSON writes a machine-readable representation of the weather data.
func JSON(w io.Writer, loc geocoding.Result, data *weather.Response) error {
	payload := struct {
		City         string            `json:"city"`
		Region       string            `json:"region,omitempty"`
		Country      string            `json:"country,omitempty"`
		Timezone     string            `json:"timezone"`
		Current      weather.Current   `json:"current"`
		CurrentUnits map[string]string `json:"current_units,omitempty"`
		Daily        weather.Daily     `json:"daily"`
		DailyUnits   map[string]string `json:"daily_units,omitempty"`
	}{
		City:         loc.Name,
		Region:       loc.Admin1,
		Country:      loc.Country,
		Timezone:     data.Timezone,
		Current:      data.Current,
		CurrentUnits: data.CurrentUnits,
		Daily:        data.Daily,
		DailyUnits:   data.DailyUnits,
	}

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(payload)
}

func formatTemp(value float64, unit string) string {
	// Rounding through an int avoids an ugly "-0°C" for slightly negative temps.
	return fmt.Sprintf("%d%s", int(math.Round(value)), unit)
}

func formatDay(value string) string {
	t, err := time.Parse("2006-01-02", value)
	if err != nil {
		return value
	}
	return t.Format("Mon 02 Jan")
}

func timePart(value string) string {
	if i := strings.IndexByte(value, 'T'); i >= 0 {
		return value[i+1:]
	}
	return value
}
