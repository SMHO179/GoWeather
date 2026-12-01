package cmd

import (
	"github.com/SMHO179/GoWeather/internal/tui"
	"github.com/spf13/cobra"
)

func newTUICmd() *cobra.Command {
	return &cobra.Command{
		Use:     "tui",
		Aliases: []string{"ui", "interactive"},
		Short:   "Launch the interactive terminal UI",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return tui.Run(unitsFlag)
		},
	}
}
