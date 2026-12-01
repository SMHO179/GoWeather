package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/SMHO179/GoWeather/internal/geocoding"
	"github.com/SMHO179/GoWeather/internal/weather"
	"github.com/spf13/cobra"
)

// resolveCity picks the city from an argument or the GOWEATHER_CITY env var.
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

// normalizeUnits accepts a few friendly aliases for the two unit systems.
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

// fetch resolves the city and loads its weather data.
func fetch(cmd *cobra.Command, city string, days int) (*geocoding.Result, *weather.Response, error) {
	ctx := cmd.Context()

	loc, err := geocoding.NewClient().Search(ctx, city)
	if err != nil {
		return nil, nil, err
	}
	data, err := weather.NewClient().Get(ctx, loc.Latitude, loc.Longitude, days, unitsFlag)
	if err != nil {
		return nil, nil, err
	}
	return loc, data, nil
}
