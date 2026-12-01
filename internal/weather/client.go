// Package weather fetches current conditions and forecasts from Open-Meteo.
package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	endpoint       = "https://api.open-meteo.com/v1/forecast"
	currentFields  = "temperature_2m,relative_humidity_2m,apparent_temperature,is_day,precipitation,weather_code,surface_pressure,wind_speed_10m,wind_direction_10m"
	dailyFields    = "weather_code,temperature_2m_max,temperature_2m_min,sunrise,sunset"
	maxForecastDay = 16
)

// Client talks to the Open-Meteo forecast API.
type Client struct {
	http *http.Client
}

// NewClient creates a weather client with a sane request timeout.
func NewClient() *Client {
	return &Client{http: &http.Client{Timeout: 10 * time.Second}}
}

// Get retrieves the current weather and a daily forecast for a location.
// units must be "metric" or "imperial"; days is clamped to 1..16.
func (c *Client) Get(ctx context.Context, lat, lon float64, days int, units string) (*Response, error) {
	if days < 1 {
		days = 1
	}
	if days > maxForecastDay {
		days = maxForecastDay
	}

	u, err := url.Parse(endpoint)
	if err != nil {
		return nil, fmt.Errorf("invalid weather endpoint: %w", err)
	}
	q := u.Query()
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
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("weather request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("weather API returned %s", resp.Status)
	}

	var payload Response
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, fmt.Errorf("invalid weather response: %w", err)
	}
	return &payload, nil
}
