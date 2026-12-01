package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/SMHO179/GoWeather/internal/geocoding"
	"github.com/SMHO179/GoWeather/internal/weather"
	"github.com/spf13/cobra"
)

func resolveCity(args []string) (string, error) {
	if len(args) > 0 {
		if city := strings.TrimSpace(args[0]); city != "" {
			return city, nil
		}
	}
	if city := strings.TrimSpace(os.Getenv("GOWEATHER_CITY")); city != "" {
		return city, nil
	}
	return "", fmt.Errorf("please provide a city (e.g. goweather current London) or set GOWEATHER_CITY")
}

func normalizeUnits(value string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "metric", "m", "c", "celsius":
		return "metric", nil
	case "imperial", "i", "f", "fahrenheit":
		return "imperial", nil
	default:
		return "", fmt.Errorf("invalid units %q: use metric or imperial", value)
	}
}

func fetch(cmd *cobra.Command, city string, days int) (*geocoding.Result, *weather.Response, error) {
	ctx := cmd.Context()

	loc, err := geocoding.Search(ctx, city)
	if err != nil {
		return nil, nil, err
	}
	data, err := weather.Get(ctx, loc.Latitude, loc.Longitude, days, unitsFlag)
	if err != nil {
		return nil, nil, err
	}
	return loc, data, nil
}
