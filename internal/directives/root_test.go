package directives_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/weeb-vip/key-management-service/config"
	"github.com/weeb-vip/key-management-service/http/handlers/requestinfo"
	"github.com/weeb-vip/key-management-service/internal/directives"
	"github.com/weeb-vip/key-management-service/internal/errors"
)

// contextWithHeaders runs the requestinfo handler over a request carrying the
// given headers, and returns the context the directive would see.
func contextWithHeaders(t *testing.T, headers map[string]string) context.Context {
	t.Helper()

	request := httptest.NewRequest(http.MethodPost, "/graphql", nil)
	for name, value := range headers {
		request.Header.Set(name, value)
	}

	var captured context.Context
	handler := requestinfo.Handler()(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		captured = r.Context()
	}))
	handler.ServeHTTP(httptest.NewRecorder(), request)

	return captured
}

func TestProtected(t *testing.T) {
	t.Parallel()

	securityConfig := config.SecurityConfig{
		Rules: map[string]config.SecurityRule{
			"keys": {Header: "x-api-key", Value: "secret"},
		},
	}
	next := func(context.Context) (interface{}, error) { return "resolved", nil }

	t.Run("resolves when the header matches the rule", func(t *testing.T) {
		t.Parallel()
		a := assert.New(t)

		ctx := contextWithHeaders(t, map[string]string{"x-api-key": "secret"})

		result, err := directives.Protected(securityConfig)(ctx, nil, next, "keys")
		a.NoError(err)
		a.Equal("resolved", result)
	})

	t.Run("rejects when the header is missing", func(t *testing.T) {
		t.Parallel()
		a := assert.New(t)

		ctx := contextWithHeaders(t, nil)

		result, err := directives.Protected(securityConfig)(ctx, nil, next, "keys")
		a.Nil(result)
		a.ErrorIs(err, errors.ErrOperationNotPermitted)
	})

	t.Run("rejects when the header does not match", func(t *testing.T) {
		t.Parallel()
		a := assert.New(t)

		ctx := contextWithHeaders(t, map[string]string{"x-api-key": "wrong"})

		result, err := directives.Protected(securityConfig)(ctx, nil, next, "keys")
		a.Nil(result)
		a.ErrorIs(err, errors.ErrOperationNotPermitted)
	})

	t.Run("leaves operations without a rule unguarded", func(t *testing.T) {
		t.Parallel()
		a := assert.New(t)

		ctx := contextWithHeaders(t, nil)

		result, err := directives.Protected(securityConfig)(ctx, nil, next, "registerPublicKey")
		a.NoError(err)
		a.Equal("resolved", result)
	})
}
