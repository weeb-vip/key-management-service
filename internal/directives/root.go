package directives

import (
	"context"

	"github.com/99designs/gqlgen/graphql"
	"github.com/weeb-vip/key-management-service/config"
	"github.com/weeb-vip/key-management-service/graph/generated"
	"github.com/weeb-vip/key-management-service/http/handlers/requestinfo"
	"github.com/weeb-vip/key-management-service/internal/errors"
)

func GetDirectives() generated.DirectiveRoot {
	return generated.DirectiveRoot{}
}

// Protected builds the @protected directive. A field is only resolved when the
// request carries the header/value pair configured for its operation.
// Operations without a configured rule are left unguarded, matching the
// behaviour of the service this was ported from.
func Protected(cfg config.SecurityConfig) func(context.Context, interface{}, graphql.Resolver, string) (interface{}, error) {
	return func(ctx context.Context, obj interface{}, next graphql.Resolver, operation string) (interface{}, error) {
		rule, found := cfg.Rules[operation]
		if !found {
			return next(ctx)
		}

		// As in the .NET service: the header must be present, and carry
		// exactly the configured value. Header names are case-insensitive;
		// values are compared exactly. A header sent more than once never
		// matches (ASP.NET compared the whole StringValues).
		values := requestinfo.HeadersFromContext(ctx).Values(rule.Header)
		if len(values) != 1 || values[0] != rule.Value {
			return nil, errors.ErrOperationNotPermitted
		}

		return next(ctx)
	}
}
