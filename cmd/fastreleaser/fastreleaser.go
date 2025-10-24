package main

import (
	"fmt"
	"os"

	"github.com/localcompose/fastreleaser/internal/fastreleaser"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "fastreleaser",
	Short: "FastReleaser – a lightweight GitHub release orchestrator",
}

func main() {
	rootCmd.AddCommand(injectCmd, ejectCmd, createCmd, updateCmd, uploadCmd, yieldCmd)
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Creates a new draft release",
	Long: `Initializes a new draft release:
* Injects github action workflows for maintaining fastreleases into the repo
* Create a fastreleaser branch for working on preparing a draft release to publishing`,
	RunE: func(cmd *cobra.Command, args []string) error {
		version := args[0]
		return fastreleaser.RunCreate(".", version)
	},
	SilenceUsage:  true,  // <-- disables help printing on error
	SilenceErrors: false, // keep Cobra printing the error
}

var injectCmd = &cobra.Command{
	Use:   "inject",
	Short: "Injects a a tiny set of fastreleaser github action workflows",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("fastreleaser create draft – no-op")
	},
}

var ejectCmd = &cobra.Command{
	Use:   "eject",
	Short: "Safely ejects fastreleaser ",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("fastreleaser create draft – no-op")
	},
}

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update an existing draft release (placeholder)",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("fastreleaser update draft – placeholder")
	},
}

var uploadCmd = &cobra.Command{
	Use:   "upload",
	Short: "Upload draft assets with replace (placeholder)",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("fastreleaser upload draft – placeholder")
	},
}

var yieldCmd = &cobra.Command{
	Use:   "promote",
	Short: "Yield an existing draft as a published release (placeholder)",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("fastreleaser version promote – placeholder")
	},
}
