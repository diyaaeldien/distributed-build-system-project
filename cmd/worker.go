package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var coordinatorAddress string
var port string

var workerCmd = &cobra.Command{
	Use:   "worker",
	Short: "Manage worker nodes",
}

var workerStartCmd = &cobra.Command{
	Use:   "start",
	Short: "Start a worker node",

	RunE: func(cmd *cobra.Command, args []string) error {

		fmt.Printf("Worker started on port %s\n", port)
		fmt.Printf("Connecting to coordinator: %s...\n", coordinatorAddress)

		// worker.Start(coordinatorAddress)

		return nil
	},
}

func init() {
	workerStartCmd.Flags().StringVar(
		&coordinatorAddress,
		"coordinator",
		"",
		"Coordinator address",
	)

	workerStartCmd.Flags().StringVar(
		&port,
		"port",
		"",
		"Port Number",
	)

	workerStartCmd.MarkFlagRequired("coordinator")
	workerStartCmd.MarkFlagRequired("port")

	workerCmd.AddCommand(workerStartCmd)
	rootCmd.AddCommand(workerCmd)
}
