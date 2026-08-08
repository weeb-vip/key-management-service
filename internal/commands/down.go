package commands

import (
	"github.com/weeb-vip/key-management-service/db"

	"github.com/spf13/cobra"
)

// downCmd represents the down command
var downCmd = &cobra.Command{
	Use:   "down",
	Short: "roll back migrations",
	RunE: func(cmd *cobra.Command, args []string) error {
		return db.MigrateDown()
	},
}

func init() {
	migrateCmd.AddCommand(downCmd)
}
