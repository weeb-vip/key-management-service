package config_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/weeb-vip/key-management-service/config"
)

func TestKeyConfig_RetentionHours(t *testing.T) {
	t.Run("defaults to seven days", func(t *testing.T) {
		t.Setenv("KEY_RETENTION_HOURS", "")

		assert.Equal(t, 168, config.LoadConfigOrPanic().KeyConfig.RetentionHours)
	})

	t.Run("is read from KEY_RETENTION_HOURS", func(t *testing.T) {
		t.Setenv("KEY_RETENTION_HOURS", "336")

		assert.Equal(t, 336, config.LoadConfigOrPanic().KeyConfig.RetentionHours)
	})
}
