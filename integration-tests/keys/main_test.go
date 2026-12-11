//go:build integration

// Package keys holds the end-to-end tests for the switch from the .NET
// service: the migrations are run over a database shaped exactly as the .NET
// service's EF Core migration left it, then the real router (probes, CORS,
// GraphQL handler, @protected rule) is driven over HTTP against it.
//
// Every test database is created fresh and dropped afterwards. The server
// the tests connect to is configured with the same DatabaseConfig__* names
// the service reads, defaulting to the CI service container.
package keys

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/weeb-vip/key-management-service/config"
	internaldb "github.com/weeb-vip/key-management-service/internal/db"
	"github.com/weeb-vip/key-management-service/internal/logger"
)

// serverConfig is where the test databases are created.
var serverConfig config.DBConfig

func TestMain(m *testing.M) {
	defaults := map[string]string{
		config.EnvDBHost: "localhost", config.EnvDBPort: "5432",
		config.EnvDBUser: "postgres", config.EnvDBPassword: "postgres",
	}
	for k, v := range defaults {
		if os.Getenv(k) == "" {
			os.Setenv(k, v)
		}
	}
	cfg, err := config.LoadDBConfig(os.LookupEnv)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	serverConfig = cfg
	logger.Logger(logger.WithServerName("key-management-service-test"), logger.WithVersion("test"), logger.WithEnvironment("test"))

	os.Exit(m.Run())
}

// openSQL opens a plain database/sql handle (no gorm) on cfg.
func openSQL(t *testing.T, cfg config.DBConfig) *sql.DB {
	t.Helper()
	conn, err := sql.Open("pgx", internaldb.DSN(cfg))
	if err != nil {
		t.Fatalf("open %s: %v", cfg.Database, err)
	}
	t.Cleanup(func() { conn.Close() })

	return conn
}

// newDatabase creates an empty database for one test and drops it after.
func newDatabase(t *testing.T) config.DBConfig {
	t.Helper()

	admin := serverConfig
	admin.Database = "postgres"
	adminConn := openSQL(t, admin)

	cfg := serverConfig
	cfg.Database = fmt.Sprintf("kms_it_%d", time.Now().UnixNano())
	if _, err := adminConn.Exec(`CREATE DATABASE ` + cfg.Database); err != nil {
		t.Fatalf("create database: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if _, err := adminConn.ExecContext(ctx, `DROP DATABASE IF EXISTS `+cfg.Database+` WITH (FORCE)`); err != nil {
			t.Logf("drop database %s: %v", cfg.Database, err)
		}
	})

	return cfg
}
