package commands

import (
	"github.com/weeb-vip/key-management-service/config"
	"github.com/weeb-vip/key-management-service/db"

	"github.com/spf13/cobra"
)

// downCmd represents the down command
var downCmd = &cobra.Command{
	Use:   "down",
	Short: "roll back migrations (drops only the indexes this service added, never the keys table)",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.LoadConfig()
		if err != nil {
			return err
		}

		return db.MigrateDown(cfg.DBConfig)
	},
}

func init() {
	migrateCmd.AddCommand(downCmd)
}
