package cmd

import (
	"github.com/spf13/cobra"
)

func NewRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "goweather",
		Short: "Weather information in your terminal",
		Long:  "A modern weather CLI written in Go",
	}

	return rootCmd
}
