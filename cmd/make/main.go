package main

import (
	"os"

	"goc/cmd/make/commands"

	"github.com/spf13/cobra"
)

func main() {
	var rootCmd = &cobra.Command{
		Use:   "make",
		Short: "Make various project components",
	}

	// Register all commands
	rootCmd.AddCommand(commands.SecretCmd)
	rootCmd.AddCommand(commands.GenerateCmd)

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
