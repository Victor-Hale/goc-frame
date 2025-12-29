package commands

import (
	"github.com/spf13/cobra"
)

// rootCmd is the root command referenced in other command files
var rootCmd = &cobra.Command{
	Use:   "make",
	Short: "Make various project components",
}
