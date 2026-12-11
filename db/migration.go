package db

import (
	"embed"
	"errors"
	"fmt"
	"log"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/weeb-vip/key-management-service/config"
	"github.com/weeb-vip/key-management-service/internal/db"
)

// MigrationsTable is where golang-migrate records which migrations ran.
//
// It must never be EFHistoryTable: that is the .NET service's EF Core history
// table in the same database, and sharing it would corrupt both tools'
// bookkeeping and break a rollback to the .NET image. It is a constant, not
// configuration, so the deployment's DatabaseConfig__MigrationTableName
// (which names EF's table) cannot redirect it.
const MigrationsTable = "schema_migrations_key_management_go"

// EFHistoryTable is the .NET service's EF Core migrations history table.
// Nothing in this service reads or writes it.
const EFHistoryTable = "__migrations_key_management"

//go:embed migrations/*.sql
var migrations embed.FS

func newMigrate(cfg config.DBConfig) (*migrate.Migrate, error) {
	database, err := db.Open(cfg)
	if err != nil {
		return nil, err
	}
	sqlDB, err := database.DB.DB()
	if err != nil {
		return nil, err
	}

	driver, err := postgres.WithInstance(sqlDB, &postgres.Config{
		MigrationsTable: MigrationsTable,
		DatabaseName:    cfg.Database,
	})
	if err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("init migration driver: %w", err)
	}

	source, err := iofs.New(migrations, "migrations")
	if err != nil {
		_ = sqlDB.Close()
		return nil, fmt.Errorf("read embedded migrations: %w", err)
	}

	m, err := migrate.NewWithInstance("iofs", source, cfg.Database, driver)
	if err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	m.Log = migrateLogger{}

	return m, nil
}

// MigrateUp applies every pending migration to the database in cfg.
func MigrateUp(cfg config.DBConfig) (err error) {
	m, err := newMigrate(cfg)
	if err != nil {
		return err
	}
	defer closeMigrate(m, &err)

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}

	version, dirty, verr := m.Version()
	if verr == nil {
		log.Printf("migrations at version %d (dirty=%v), history in %s", version, dirty, MigrationsTable)
	}

	return nil
}

// MigrateDown rolls back every migration. None of the down migrations drops
// the keys table, so this only removes the index this service added.
func MigrateDown(cfg config.DBConfig) (err error) {
	m, err := newMigrate(cfg)
	if err != nil {
		return err
	}
	defer closeMigrate(m, &err)

	if err := m.Down(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}

	return nil
}

func closeMigrate(m *migrate.Migrate, err *error) {
	srcErr, dbErr := m.Close()
	if *err == nil {
		*err = errors.Join(srcErr, dbErr)
	}
}

type migrateLogger struct{}

func (migrateLogger) Printf(format string, v ...interface{}) { log.Printf(format, v...) }
func (migrateLogger) Verbose() bool                          { return true }
