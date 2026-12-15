package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "dsbuild",
	Short: "Distributed build system CLI",
}

func Execute() error {
	return rootCmd.Execute()
}
