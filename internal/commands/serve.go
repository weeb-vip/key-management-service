package commands

import (
	"context"

	"github.com/weeb-vip/key-management-service/config"
	"github.com/weeb-vip/key-management-service/http"
	"github.com/weeb-vip/key-management-service/internal/logger"
	"github.com/weeb-vip/key-management-service/tracing"

	"github.com/spf13/cobra"
)

// serveCmd represents the serve command
var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "start the GraphQL server",
	RunE: func(cmd *cobra.Command, args []string) error {
		// Load config first to get service name and version
		cfg := config.LoadConfigOrPanic()

		// Initialize logger
		logger.Logger(
			logger.WithServerName(cfg.AppConfig.APPName),
			logger.WithVersion(cfg.AppConfig.Version),
			logger.WithEnvironment(cfg.AppConfig.Env),
		)

		// Initialize tracing
		ctx := context.Background()
		tracedCtx, err := tracing.InitTracing(ctx)
		if err != nil {
			log := logger.FromCtx(ctx)
			log.Error().Err(err).Msg("Failed to initialize tracing")
			// Continue without tracing if initialization fails
			tracedCtx = ctx
		} else {
			defer func() {
				if err := tracing.Shutdown(context.Background()); err != nil {
					log := logger.FromCtx(tracedCtx)
					log.Error().Err(err).Msg("Error shutting down tracing")
				}
			}()
			log := logger.FromCtx(tracedCtx)
			log.Info().Msg("Tracing initialized successfully")
		}

		// Start the server with traced context
		return http.StartServerWithContext(tracedCtx)
	},
}

func init() {
	rootCmd.AddCommand(serveCmd)
}
