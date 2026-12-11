package http

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/go-chi/chi"
	"github.com/rs/cors"
	"github.com/weeb-vip/key-management-service/config"
	"github.com/weeb-vip/key-management-service/http/handlers"
	"github.com/weeb-vip/key-management-service/http/middleware"
	"github.com/weeb-vip/key-management-service/internal/db"
	"github.com/weeb-vip/key-management-service/internal/logger"
	"github.com/weeb-vip/key-management-service/metrics"
)

// SetupServer builds the router over an open database.
//
// Probes: /livez only says the process is serving HTTP; /readyz also checks
// the database. They match the paths the .NET service served, which the
// deployment's probes use; /healthcheck is kept as an alias of /livez.
func SetupServer(ctx context.Context, cfg config.Config, database *db.DB) *chi.Mux {
	router := chi.NewRouter()

	// Add gzip compression middleware (exclude /metrics)
	router.Use(middleware.SelectiveGzipMiddleware("/metrics"))

	// Add tracing middleware to all routes
	router.Use(middleware.TracingMiddleware())

	// Browser CORS only. A request whose Origin is not listed (such as the
	// router's in-cluster Origin, which the registerPublicKey security rule
	// checks) is still served, just without CORS response headers.
	router.Use(cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:8081", "http://localhost:3000"},
		AllowCredentials: true,
		Debug:            false,
	}).Handler)

	router.Handle("/ui/playground", playground.Handler("GraphQL playground", "/graphql"))
	router.Handle("/graphql", handlers.BuildRootHandler(ctx, cfg, database))
	router.Handle("/livez", handlers.HealthCheckHandler())
	router.Handle("/healthcheck", handlers.HealthCheckHandler())
	router.Handle("/readyz", handlers.ReadinessHandler(database))
	router.Handle("/metrics", metrics.NewPrometheusInstance().Handler())

	return router
}

// StartServerWithContext opens the database, serves until SIGINT/SIGTERM,
// then drains in-flight requests before closing the database, so a
// registration that is mid-insert at shutdown finishes (and is answered)
// rather than being cut off.
func StartServerWithContext(ctx context.Context, cfg config.Config) error {
	log := logger.FromCtx(ctx)

	database, err := db.Open(cfg.DBConfig)
	if err != nil {
		return err
	}
	defer database.Close()

	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.AppConfig.Port),
		Handler:           SetupServer(ctx, cfg, database),
		ReadHeaderTimeout: 10 * time.Second,
	}

	signalCtx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	serveErr := make(chan error, 1)
	go func() {
		log.Info().Int("port", cfg.AppConfig.Port).Msg("Starting GraphQL server")
		serveErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		return err
	case <-signalCtx.Done():
	}

	log.Info().Msg("Shutting down GraphQL server")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-serveErr; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}
