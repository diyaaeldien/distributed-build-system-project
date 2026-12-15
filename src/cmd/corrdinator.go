package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	coordinatorPort int
)

var coordinatorCmd = &cobra.Command{
	Use:   "coordinator",
	Short: "Manage coordinator nodes",
}

var coordinatorStartCmd = &cobra.Command{
	Use:   "start",
	Short: "Start a coordinator node",

	RunE: func(cmd *cobra.Command, args []string) error {
		if coordinatorPort < 1 || coordinatorPort > 65535 {
			fmt.Fprintf(os.Stderr, "Error: port must be between 1 and 65535\n")
			os.Exit(1)
		}

		fmt.Printf("Starting coordinator on port %d\n", coordinatorPort)

		// coordinator.Start(coordinatorPort)

		return nil
	},
}

func init() {
	coordinatorStartCmd.Flags().IntVarP(
		&coordinatorPort,
		"port",
		"p",
		0,
		"Coordinator listening port",
	)

	coordinatorStartCmd.MarkFlagRequired("port")
	coordinatorCmd.AddCommand(coordinatorStartCmd)
	rootCmd.AddCommand(coordinatorCmd)
}
