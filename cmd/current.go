package cmd

import (
	"github.com/SMHO179/GoWeather/internal/output"
	"github.com/spf13/cobra"
)

func newCurrentCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "current [city]",
		Aliases: []string{"now"},
		Short:   "Show the current weather for a city",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			city, err := resolveCity(args)
			if err != nil {
				return err
			}
			loc, data, err := fetch(cmd, city, 1)
			if err != nil {
				return err
			}
			if jsonFlag {
				return output.JSON(cmd.OutOrStdout(), *loc, data)
			}
			output.Current(cmd.OutOrStdout(), *loc, data, unitsFlag)
			return nil
		},
	}
}
