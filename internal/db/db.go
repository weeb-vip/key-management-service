package db

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/weeb-vip/key-management-service/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

type DB struct {
	DB *gorm.DB
}

// DSN builds a Postgres URL for cfg. Credentials are URL-escaped, so any
// character is safe in the password.
func DSN(cfg config.DBConfig) string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(cfg.User, cfg.Password),
		Host:     cfg.Host + ":" + strconv.FormatUint(uint64(cfg.Port), 10),
		Path:     "/" + cfg.Database,
		RawQuery: url.Values{"sslmode": []string{cfg.SSLMode}}.Encode(),
	}

	return u.String()
}

// Open connects to Postgres and verifies the connection.
func Open(cfg config.DBConfig) (*DB, error) {
	db, err := gorm.Open(postgres.Open(DSN(cfg)), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Warn),
	})
	if err != nil {
		// The error never contains the DSN, so the password is not logged.
		return nil, fmt.Errorf("connect to postgres %s:%d/%s as %s: %w", cfg.Host, cfg.Port, cfg.Database, cfg.User, err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get database connection: %w", err)
	}

	// Each request takes its own pooled connection for the length of one
	// statement or transaction; nothing is shared between requests.
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)

	if err := db.Use(&TracingPlugin{}); err != nil {
		return nil, fmt.Errorf("register tracing plugin: %w", err)
	}

	return &DB{DB: db}, nil
}

// NewDatabase is Open, panicking on failure.
func NewDatabase(cfg config.DBConfig) *DB {
	database, err := Open(cfg)
	if err != nil {
		panic(err)
	}

	return database
}

// Ping checks the database is reachable.
func (d *DB) Ping(ctx context.Context) error {
	sqlDB, err := d.DB.DB()
	if err != nil {
		return err
	}

	return sqlDB.PingContext(ctx)
}

// Close releases the connection pool.
func (d *DB) Close() error {
	sqlDB, err := d.DB.DB()
	if err != nil {
		return err
	}

	return sqlDB.Close()
}
