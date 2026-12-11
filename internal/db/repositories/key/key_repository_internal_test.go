package key

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// dryRunDB builds SQL without ever opening a connection.
func dryRunDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(mysql.New(mysql.Config{
		DSN:                       "user:pass@tcp(127.0.0.1:1)/db?parseTime=True",
		SkipInitializeWithVersion: true,
	}), &gorm.Config{DryRun: true, DisableAutomaticPing: true})
	if err != nil {
		t.Fatalf("open dry-run db: %v", err)
	}

	return db
}

func TestKeysCreatedSince(t *testing.T) {
	t.Parallel()
	t.Run("filters out soft deleted keys and keys created before the cutoff", func(t *testing.T) {
		t.Parallel()
		a := assert.New(t)
		since := time.Date(2026, 12, 4, 15, 0, 0, 0, time.UTC)

		stmt := keysCreatedSince(dryRunDB(t), since).Find(&[]*Key{}).Statement

		a.Equal("SELECT * FROM `keys` WHERE deleted_at IS NULL AND created_at >= ?", stmt.SQL.String())
		a.Equal([]interface{}{since}, stmt.Vars)
	})

	t.Run("only filters out soft deleted keys when there is no cutoff", func(t *testing.T) {
		t.Parallel()
		a := assert.New(t)

		stmt := keysCreatedSince(dryRunDB(t), time.Time{}).Find(&[]*Key{}).Statement

		a.Equal("SELECT * FROM `keys` WHERE deleted_at IS NULL", stmt.SQL.String())
		a.Empty(stmt.Vars)
	})
}
