// Package geocoding resolves city names into coordinates with Open-Meteo.
package geocoding

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/SMHO179/GoWeather/internal/httpjson"
)

const endpoint = "https://geocoding-api.open-meteo.com/v1/search"

func Search(ctx context.Context, name string) (*Result, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("city name cannot be empty")
	}

	q := url.Values{}
	q.Set("name", name)
	q.Set("count", "1")
	q.Set("language", "en")
	q.Set("format", "json")

	var payload Response
	if err := httpjson.Get(ctx, endpoint+"?"+q.Encode(), &payload); err != nil {
		return nil, fmt.Errorf("geocoding: %w", err)
	}
	if len(payload.Results) == 0 {
		return nil, fmt.Errorf("no location found for %q", name)
	}
	return &payload.Results[0], nil
}
