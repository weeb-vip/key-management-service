package commands

import (
	"context"

	"github.com/weeb-vip/key-management-service/config"
	"github.com/weeb-vip/key-management-service/internal/db"
	keyrepo "github.com/weeb-vip/key-management-service/internal/db/repositories/key"
	"github.com/weeb-vip/key-management-service/internal/logger"
	keyservice "github.com/weeb-vip/key-management-service/internal/services/key"

	"github.com/spf13/cobra"
)

const defaultKeyTTLHours = 72

// archiveKeysCmd removes keys that have aged out of the retention window.
var archiveKeysCmd = &cobra.Command{
	Use:   "archive-keys",
	Short: "remove keys older than the retention window",
	RunE: func(cmd *cobra.Command, args []string) error {
		keyTTLHours, err := cmd.Flags().GetInt("key-ttl-hours")
		if err != nil {
			return err
		}

		cfg := config.LoadConfigOrPanic()
		logger.Logger(
			logger.WithServerName(cfg.AppConfig.APPName),
			logger.WithVersion(cfg.AppConfig.Version),
			logger.WithEnvironment(cfg.AppConfig.Env),
		)

		ctx := context.Background()
		log := logger.FromCtx(ctx)

		database := db.NewDatabase(cfg.DBConfig)
		service := keyservice.NewKeyService(keyrepo.NewKeyRepository(database))

		if err := service.CleanupKeys(ctx, keyTTLHours); err != nil {
			log.Error().Err(err).Int("key_ttl_hours", keyTTLHours).Msg("Failed to archive keys")

			return err
		}

		log.Info().Int("key_ttl_hours", keyTTLHours).Msg("Archived keys older than retention window")

		return nil
	},
}

func init() {
	rootCmd.AddCommand(archiveKeysCmd)

	archiveKeysCmd.Flags().Int("key-ttl-hours", defaultKeyTTLHours, "age in hours past which a key is removed")
}
