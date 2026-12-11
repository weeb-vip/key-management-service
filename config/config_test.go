package config_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/weeb-vip/key-management-service/config"
)

// inheritedEnv is what the shared graphql chart puts in every service's
// configmap, key-management's included: an unrelated (PlanetScale MySQL)
// database. None of it may reach the DB config.
var inheritedEnv = map[string]string{
	"DBHOST":           "us-east.connect.psdb.cloud",
	"DBNAME":           "test",
	"DBPORT":           "3306",
	"DBUSERNAME":       "planetscale-user",
	"DBPASSWORD":       "planetscale-password",
	"DBSSL":            "true",
	"DBMIGRATIONTABLE": "__migrations_wrong",
}

// productionEnv is key-management's own configmap entries.
var productionEnv = map[string]string{
	"DatabaseConfig__Host":               "postgres-key-management-postgresql.datalayer.svc.cluster.local",
	"DatabaseConfig__Port":               "5432",
	"DatabaseConfig__Database":           "keymanagement",
	"DatabaseConfig__User":               "postgres",
	"DatabaseConfig__Password":           "s3cr:t@/pw",
	"DatabaseConfig__MigrationTableName": "__migrations_key_management",
	"ASPNETCORE_URLS":                    "http://+:3000",
}

// setEnv sets envs for the test, after blanking every DatabaseConfig__*
// variable the surrounding environment (e.g. CI) may set; the loader treats
// an empty value as unset.
func setEnv(t *testing.T, envs ...map[string]string) {
	t.Helper()
	for _, name := range []string{
		config.EnvDBHost, config.EnvDBPort, config.EnvDBDatabase,
		config.EnvDBUser, config.EnvDBPassword, config.EnvDBSSLMode,
	} {
		t.Setenv(name, "")
	}
	for _, env := range envs {
		for k, v := range env {
			t.Setenv(k, v)
		}
	}
}

func TestLoadConfig_ReadsDatabaseConfigAndIgnoresInheritedDBVars(t *testing.T) {
	setEnv(t, inheritedEnv, productionEnv)

	cfg, err := config.LoadConfig()
	require.NoError(t, err)

	assert.Equal(t, config.DBConfig{
		Host:     "postgres-key-management-postgresql.datalayer.svc.cluster.local",
		Port:     5432,
		Database: "keymanagement",
		User:     "postgres",
		Password: "s3cr:t@/pw",
		SSLMode:  "disable",
	}, cfg.DBConfig)
}

func TestLoadConfig_InheritedDBVarsAloneNeverSelectThatDatabase(t *testing.T) {
	// Only the inherited variables are set: the result must be the local
	// defaults, never the PlanetScale host or credentials.
	setEnv(t, inheritedEnv)

	cfg, err := config.LoadConfig()
	require.NoError(t, err)

	assert.Equal(t, "localhost", cfg.DBConfig.Host)
	assert.Equal(t, uint(5432), cfg.DBConfig.Port)
	assert.Equal(t, "keymanagement", cfg.DBConfig.Database)
	assert.Equal(t, "postgres", cfg.DBConfig.User)
	assert.Empty(t, cfg.DBConfig.Password)
	assert.Equal(t, "disable", cfg.DBConfig.SSLMode)
}

func TestLoadDBConfig_OnlyConsultsDatabaseConfigNames(t *testing.T) {
	t.Parallel()

	var asked []string
	_, err := config.LoadDBConfig(func(name string) (string, bool) {
		asked = append(asked, name)
		return "", false
	})
	require.NoError(t, err)

	assert.ElementsMatch(t, []string{
		config.EnvDBHost, config.EnvDBPort, config.EnvDBDatabase,
		config.EnvDBUser, config.EnvDBPassword, config.EnvDBSSLMode,
	}, asked)
	for _, name := range asked {
		assert.Regexp(t, `^DatabaseConfig__`, name)
	}
}

func TestLoadDBConfig_RejectsABadPort(t *testing.T) {
	t.Parallel()

	for _, port := range []string{"abc", "0", "70000", "-1"} {
		_, err := config.LoadDBConfig(func(name string) (string, bool) {
			if name == config.EnvDBPort {
				return port, true
			}
			return "", false
		})
		assert.Error(t, err, port)
	}
}

func TestLoadConfig_SecurityRulesFromProductionEnv(t *testing.T) {
	setEnv(t, map[string]string{
		"Security__Rules__registerPublicKey__Header": "Origin",
		"Security__Rules__registerPublicKey__Value":  "http://cosmo-router.weeb.svc.cluster.local",
	})

	cfg, err := config.LoadConfig()
	require.NoError(t, err)

	assert.Equal(t, map[string]config.SecurityRule{
		"registerPublicKey": {Header: "Origin", Value: "http://cosmo-router.weeb.svc.cluster.local"},
	}, cfg.SecurityConfig.Rules)
}

func TestLoadSecurityRules(t *testing.T) {
	t.Parallel()

	t.Run("parses several operations and ignores unrelated variables", func(t *testing.T) {
		t.Parallel()

		rules, err := config.LoadSecurityRules([]string{
			"PATH=/usr/bin",
			"Security__Rules__registerPublicKey__Header=Origin",
			"Security__Rules__registerPublicKey__Value=http://router=with=equals",
			"Security__Rules__keys__Header=x-api-key",
			"Security__Rules__keys__Value=secret",
			"SecurityRulesNot=1",
		})
		require.NoError(t, err)
		assert.Equal(t, map[string]config.SecurityRule{
			"registerPublicKey": {Header: "Origin", Value: "http://router=with=equals"},
			"keys":              {Header: "x-api-key", Value: "secret"},
		}, rules)
	})

	t.Run("matches the prefix and field case-insensitively but keeps the operation's case", func(t *testing.T) {
		t.Parallel()

		rules, err := config.LoadSecurityRules([]string{
			"SECURITY__RULES__registerPublicKey__HEADER=Origin",
			"security__rules__registerPublicKey__value=v",
		})
		require.NoError(t, err)
		assert.Equal(t, map[string]config.SecurityRule{"registerPublicKey": {Header: "Origin", Value: "v"}}, rules)
	})

	t.Run("no rules leaves every operation unguarded", func(t *testing.T) {
		t.Parallel()

		rules, err := config.LoadSecurityRules([]string{"PATH=/usr/bin"})
		require.NoError(t, err)
		assert.Empty(t, rules)
	})

	t.Run("a rule missing its value is an error, not an open operation", func(t *testing.T) {
		t.Parallel()

		_, err := config.LoadSecurityRules([]string{"Security__Rules__registerPublicKey__Header=Origin"})
		assert.ErrorContains(t, err, "registerPublicKey")
	})

	t.Run("a rule missing its header is an error", func(t *testing.T) {
		t.Parallel()

		_, err := config.LoadSecurityRules([]string{"Security__Rules__registerPublicKey__Value=x"})
		assert.Error(t, err)
	})

	t.Run("an empty value is an error", func(t *testing.T) {
		t.Parallel()

		_, err := config.LoadSecurityRules([]string{
			"Security__Rules__registerPublicKey__Header=Origin",
			"Security__Rules__registerPublicKey__Value=",
		})
		assert.Error(t, err)
	})

	t.Run("an unknown field is an error", func(t *testing.T) {
		t.Parallel()

		_, err := config.LoadSecurityRules([]string{"Security__Rules__registerPublicKey__Heder=Origin"})
		assert.Error(t, err)
	})
}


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
