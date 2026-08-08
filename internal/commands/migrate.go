package commands

import (
	"fmt"

	"github.com/spf13/cobra"
)

// migrateCmd represents the migrate command
var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "manage database migrations",
	RunE: func(cmd *cobra.Command, args []string) error {
		// error need to call subcommand
		return fmt.Errorf("please call subcommand")
	},
}

func init() {
	rootCmd.AddCommand(migrateCmd)
}
