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
	RunE:  runArchiveKeys,
}

func runArchiveKeys(cmd *cobra.Command, _ []string) error {
	keyTTLHours, err := cmd.Flags().GetInt("key-ttl-hours")
	if err != nil {
		return err
	}

	cfg, err := config.LoadConfig()
	if err != nil {
		return err
	}
	logger.Logger(
		logger.WithServerName(cfg.AppConfig.APPName),
		logger.WithVersion(cfg.AppConfig.Version),
		logger.WithEnvironment(cfg.AppConfig.Env),
	)

	ctx := context.Background()
	log := logger.FromCtx(ctx)

	database, err := db.Open(cfg.DBConfig)
	if err != nil {
		return err
	}
	defer database.Close()
	service := keyservice.NewKeyService(keyrepo.NewKeyRepository(database))

	if err := service.CleanupKeys(ctx, keyTTLHours); err != nil {
		log.Error().Err(err).Int("key_ttl_hours", keyTTLHours).Msg("Failed to archive keys")

		return err
	}

	log.Info().Int("key_ttl_hours", keyTTLHours).Msg("Archived keys older than retention window")

	return nil
}

func init() {
	rootCmd.AddCommand(archiveKeysCmd)

	archiveKeysCmd.Flags().Int("key-ttl-hours", defaultKeyTTLHours, "age in hours past which a key is removed")
}
