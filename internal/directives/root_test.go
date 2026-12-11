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

// TestProtectedProductionRule exercises the rule production configures for
// registerPublicKey (Security__Rules__registerPublicKey__Header=Origin, Value
// the in-cluster router URL), as loaded from the environment.
func TestProtectedProductionRule(t *testing.T) {
	t.Parallel()

	rules, err := config.LoadSecurityRules([]string{
		"Security__Rules__registerPublicKey__Header=Origin",
		"Security__Rules__registerPublicKey__Value=http://cosmo-router.weeb.svc.cluster.local",
	})
	if err != nil {
		t.Fatalf("load rules: %v", err)
	}
	protected := directives.Protected(config.SecurityConfig{Rules: rules})
	next := func(context.Context) (interface{}, error) { return "resolved", nil }

	cases := []struct {
		name      string
		operation string
		headers   http.Header
		allowed   bool
	}{
		{"router origin", "registerPublicKey", http.Header{"Origin": {"http://cosmo-router.weeb.svc.cluster.local"}}, true},
		{"no origin", "registerPublicKey", http.Header{}, false},
		{"empty origin", "registerPublicKey", http.Header{"Origin": {""}}, false},
		{"other origin", "registerPublicKey", http.Header{"Origin": {"https://weeb.vip"}}, false},
		{"value differs only in case", "registerPublicKey", http.Header{"Origin": {"HTTP://COSMO-ROUTER.WEEB.SVC.CLUSTER.LOCAL"}}, false},
		{"value with trailing slash", "registerPublicKey", http.Header{"Origin": {"http://cosmo-router.weeb.svc.cluster.local/"}}, false},
		{"origin sent twice", "registerPublicKey", http.Header{"Origin": {"http://cosmo-router.weeb.svc.cluster.local", "http://cosmo-router.weeb.svc.cluster.local"}}, false},
		{"keys stays public", "keys", http.Header{}, true},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a := assert.New(t)

			request := httptest.NewRequest(http.MethodPost, "/graphql", nil)
			for name, values := range tc.headers {
				for _, value := range values {
					request.Header.Add(name, value)
				}
			}
			var ctx context.Context
			requestinfo.Handler()(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				ctx = r.Context()
			})).ServeHTTP(httptest.NewRecorder(), request)

			result, err := protected(ctx, nil, next, tc.operation)
			if tc.allowed {
				a.NoError(err)
				a.Equal("resolved", result)
			} else {
				a.Nil(result)
				a.ErrorIs(err, errors.ErrOperationNotPermitted)
			}
		})
	}
}

func TestProtectedRuleHeaderNameIsCaseInsensitive(t *testing.T) {
	t.Parallel()
	a := assert.New(t)

	protected := directives.Protected(config.SecurityConfig{Rules: map[string]config.SecurityRule{
		"registerPublicKey": {Header: "oRiGiN", Value: "http://router"},
	}})
	ctx := contextWithHeaders(t, map[string]string{"Origin": "http://router"})

	result, err := protected(ctx, nil, func(context.Context) (interface{}, error) { return "resolved", nil }, "registerPublicKey")
	a.NoError(err)
	a.Equal("resolved", result)
}
