package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/weeb-vip/key-management-service/config"
	"github.com/weeb-vip/key-management-service/graph"
	"github.com/weeb-vip/key-management-service/graph/generated"
	"github.com/weeb-vip/key-management-service/http/handlers/logger"
	"github.com/weeb-vip/key-management-service/http/handlers/requestinfo"
	"github.com/weeb-vip/key-management-service/http/middleware"
	"github.com/weeb-vip/key-management-service/internal/db"
	keyrepo "github.com/weeb-vip/key-management-service/internal/db/repositories/key"
	"github.com/weeb-vip/key-management-service/internal/directives"
	keyservice "github.com/weeb-vip/key-management-service/internal/services/key"
)

// BuildRootHandler builds the GraphQL handler over database.
func BuildRootHandler(ctx context.Context, conf config.Config, database *db.DB) http.Handler {
	srv := newServer(buildResolvers(ctx, conf, database), conf)

	// Add GraphQL tracing extension
	srv.Use(&middleware.GraphQLTracingExtension{})

	return requestinfo.Handler()(logger.Handler()(srv))
}

func buildResolvers(ctx context.Context, conf config.Config, database *db.DB) *graph.Resolver {
	keyRepository := keyrepo.NewKeyRepository(database)
	keyService := keyservice.NewKeyService(
		keyRepository,
		keyservice.WithRetentionWindow(time.Duration(conf.KeyConfig.RetentionHours)*time.Hour),
	)

	return &graph.Resolver{
		Config:     conf,
		KeyService: keyService,
		Context:    ctx,
	}
}

func newServer(resolvers *graph.Resolver, conf config.Config) *handler.Server {
	cfg := generated.Config{Resolvers: resolvers, Directives: directives.GetDirectives()}
	cfg.Directives.Protected = directives.Protected(conf.SecurityConfig)

	srv := handler.NewDefaultServer(generated.NewExecutableSchema(cfg))
	srv.SetErrorPresenter(ErrorPresenter)

	return srv
}
