package handlers_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/weeb-vip/key-management-service/http/handlers"
)

type pinger func(context.Context) error

func (p pinger) Ping(ctx context.Context) error { return p(ctx) }

func TestReadinessHandler(t *testing.T) {
	t.Parallel()

	t.Run("ready while the database answers", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		handlers.ReadinessHandler(pinger(func(context.Context) error { return nil })).
			ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("not ready when the database does not", func(t *testing.T) {
		t.Parallel()
		rec := httptest.NewRecorder()
		handlers.ReadinessHandler(pinger(func(context.Context) error { return errors.New("down") })).
			ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/readyz", nil))
		assert.Equal(t, http.StatusServiceUnavailable, rec.Code)
	})
}

func TestHealthCheckHandler(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	handlers.HealthCheckHandler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/livez", nil))
	assert.Equal(t, http.StatusOK, rec.Code)
}
