package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	projectDir string
	outputDir  string
)

var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "Submit build jobs",
}

var buildSubmitCmd = &cobra.Command{
	Use:   "submit",
	Short: "Submit a new build job",

	RunE: func(cmd *cobra.Command, args []string) error {

		fmt.Println("Submitting project to dsbuild network")
		fmt.Printf("Project directory: %s\n", projectDir)
		fmt.Printf("Build output directory: %s\n", outputDir)

		// worker.Start(coordinatorAddress)

		return nil
	},
}

func init() {
	buildSubmitCmd.Flags().StringVar(
		&projectDir,
		"path",
		"",
		"Project Directory",
	)
	buildSubmitCmd.Flags().StringVar(
		&outputDir,
		"output",
		"",
		"Output Directory",
	)

	buildSubmitCmd.MarkFlagRequired("path")
	buildSubmitCmd.MarkFlagRequired("output")

	buildCmd.AddCommand(buildSubmitCmd)
	rootCmd.AddCommand(buildCmd)
}
