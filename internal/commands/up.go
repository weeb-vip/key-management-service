package commands

import (
	"github.com/weeb-vip/key-management-service/config"
	"github.com/weeb-vip/key-management-service/db"

	"github.com/spf13/cobra"
)

func runMigrateUp(*cobra.Command, []string) error {
	cfg, err := config.LoadConfig()
	if err != nil {
		return err
	}

	return db.MigrateUp(cfg.DBConfig)
}

// upCmd represents the up command
var upCmd = &cobra.Command{
	Use:   "up",
	Short: "run pending migrations",
	RunE:  runMigrateUp,
}

func init() {
	migrateCmd.AddCommand(upCmd)
}
