package cmd

import (
	"fmt"
	"strconv"

	"github.com/SMHO179/GoWeather/internal/output"
	"github.com/spf13/cobra"
)

const maxDays = 16

func newForecastCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "forecast [city] [days]",
		Aliases: []string{"fc"},
		Short:   "Show the daily forecast (default 3 days, max 16)",
		Args:    cobra.MaximumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cityArg := ""
			days := 3

			if len(args) > 0 {
				if n, err := strconv.Atoi(args[0]); err == nil && len(args) == 1 {
					// "goweather forecast 5" uses GOWEATHER_CITY as the city.
					days = n
				} else {
					cityArg = args[0]
				}
			}
			if len(args) > 1 {
				n, err := strconv.Atoi(args[1])
				if err != nil {
					return fmt.Errorf("days must be a number between 1 and %d", maxDays)
				}
				days = n
			}
			if days < 1 || days > maxDays {
				return fmt.Errorf("days must be between 1 and %d", maxDays)
			}

			city, err := resolveCity([]string{cityArg})
			if err != nil {
				return err
			}
			loc, data, err := fetch(cmd, city, days)
			if err != nil {
				return err
			}
			if jsonFlag {
				return output.JSON(cmd.OutOrStdout(), *loc, data)
			}
			output.Forecast(cmd.OutOrStdout(), *loc, data, unitsFlag)
			return nil
		},
	}
}
