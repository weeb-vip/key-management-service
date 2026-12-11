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

func BuildRootHandler(conf config.Config) http.Handler {
	srv := newServer(buildResolvers(conf, nil), conf)

	return requestinfo.Handler()(logger.Handler()(srv))
}

func BuildRootHandlerWithContext(ctx context.Context, conf config.Config) http.Handler {
	srv := newServer(buildResolvers(conf, ctx), conf)

	// Add GraphQL tracing extension
	srv.Use(&middleware.GraphQLTracingExtension{})

	return requestinfo.Handler()(logger.Handler()(srv))
}

func buildResolvers(conf config.Config, ctx context.Context) *graph.Resolver {
	database := db.NewDatabase(conf.DBConfig)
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
