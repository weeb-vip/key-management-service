package commands

import (
	"os"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "key-management-service",
	Short: "public key storage for auth services",
	Long: `A simple public key store.

Auth services that sign JWTs with asymmetric keys can publish their public
keys here, and consumers can fetch them. Keys are removed once they age out
of the retention window.`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
