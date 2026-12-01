package cmd

import (
	"os"

	"github.com/SMHO179/GoWeather/internal/output"
	"github.com/SMHO179/GoWeather/internal/tui"
	"github.com/SMHO179/GoWeather/internal/version"
	"github.com/spf13/cobra"
)

var (
	unitsFlag   string
	jsonFlag    bool
	noColorFlag bool
)

// NewRootCmd builds the root command with all subcommands attached.
func NewRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "goweather",
		Short:         "Weather information in your terminal",
		Long:          "GoWeather is a modern, fast weather CLI powered by the free Open-Meteo API.",
		Version:       version.Version,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Running with no subcommand opens the interactive UI.
			return tui.Run(unitsFlag)
		},
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			units, err := normalizeUnits(unitsFlag)
			if err != nil {
				return err
			}
			unitsFlag = units
			output.SetColor(!noColorFlag && os.Getenv("NO_COLOR") == "")
			return nil
		},
	}

	root.PersistentFlags().StringVarP(&unitsFlag, "units", "u", "metric", "Unit system: metric or imperial")
	root.PersistentFlags().BoolVar(&jsonFlag, "json", false, "Print raw JSON instead of formatted output")
	root.PersistentFlags().BoolVar(&noColorFlag, "no-color", false, "Disable colored output")

	root.AddCommand(newCurrentCmd(), newForecastCmd(), newTUICmd(), newVersionCmd())
	return root
}
