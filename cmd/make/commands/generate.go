package commands

import (
	"fmt"

	"goc/pkg/generator"

	"github.com/spf13/cobra"
)

// GenerateCmd is the parent command for all code generation
var GenerateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate code files for various project components",
}

// GenerateHandlerCmd generates HTTP handler files
var GenerateHandlerCmd = &cobra.Command{
	Use:   "handler [name]",
	Short: "Generate HTTP handler files (handler.go, request.go, response.go)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		err := generator.GenerateHandler(name)
		if err != nil {
			fmt.Printf("Error generating handler: %v\n", err)
			return
		}
		fmt.Printf("✅ Successfully generated %s handler files!\n", name)
	},
}

// GenerateDomainCmd generates domain layer files
var GenerateDomainCmd = &cobra.Command{
	Use:   "domain [name]",
	Short: "Generate domain layer files (entity.go, repository.go, service.go, value.go)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		err := generator.GenerateDomain(name)
		if err != nil {
			fmt.Printf("Error generating domain: %v\n", err)
			return
		}
		fmt.Printf("✅ Successfully generated %s domain files!\n", name)
	},
}

func init() {
	// Add subcommands to generate command
	GenerateCmd.AddCommand(GenerateHandlerCmd)
	GenerateCmd.AddCommand(GenerateDomainCmd)

	// Register generate command with root
	rootCmd.AddCommand(GenerateCmd)
}
