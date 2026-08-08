package commands

import (
	"github.com/weeb-vip/key-management-service/db"

	"github.com/spf13/cobra"
)

// upCmd represents the up command
var upCmd = &cobra.Command{
	Use:   "up",
	Short: "run pending migrations",
	RunE: func(cmd *cobra.Command, args []string) error {
		return db.MigrateUp()
	},
}

func init() {
	migrateCmd.AddCommand(upCmd)
}
