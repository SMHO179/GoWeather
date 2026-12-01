// Package weather fetches current conditions and forecasts from Open-Meteo.
package weather

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/SMHO179/GoWeather/internal/httpjson"
)

const (
	endpoint       = "https://api.open-meteo.com/v1/forecast"
	currentFields  = "temperature_2m,relative_humidity_2m,apparent_temperature,is_day,precipitation,weather_code,surface_pressure,wind_speed_10m,wind_direction_10m"
	dailyFields    = "weather_code,temperature_2m_max,temperature_2m_min,sunrise,sunset"
	maxForecastDay = 16
)

func Get(ctx context.Context, lat, lon float64, days int, units string) (*Response, error) {
	if days < 1 {
		days = 1
	}
	if days > maxForecastDay {
		days = maxForecastDay
	}

	q := url.Values{}
	q.Set("latitude", strconv.FormatFloat(lat, 'f', -1, 64))
	q.Set("longitude", strconv.FormatFloat(lon, 'f', -1, 64))
	q.Set("current", currentFields)
	q.Set("daily", dailyFields)
	q.Set("timezone", "auto")
	q.Set("forecast_days", strconv.Itoa(days))
	if strings.EqualFold(units, "imperial") {
		q.Set("temperature_unit", "fahrenheit")
		q.Set("wind_speed_unit", "mph")
		q.Set("precipitation_unit", "inch")
	}

	var payload Response
	if err := httpjson.Get(ctx, endpoint+"?"+q.Encode(), &payload); err != nil {
		return nil, fmt.Errorf("weather: %w", err)
	}
	return &payload, nil
}
