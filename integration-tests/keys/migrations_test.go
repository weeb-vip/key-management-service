//go:build integration

package keys

import (
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/weeb-vip/key-management-service/config"
	"github.com/weeb-vip/key-management-service/db"
)

// efInitialCreate is the DDL the .NET service's EF Core migration
// 20220810145700_InitialCreate produces on Npgsql 6 with
// UseSnakeCaseNamingConvention, plus the history table EF creates before
// running it (named by DatabaseConfig__MigrationTableName in production) and
// the row it records. This is the shape of the production database. It was
// checked against a pg_dump of a database the production .NET image
// (fossapps/key-management-service:latest) migrated itself.
var efInitialCreate = []string{
	`CREATE TABLE IF NOT EXISTS __migrations_key_management (
		migration_id character varying(150) NOT NULL,
		product_version character varying(32) NOT NULL,
		CONSTRAINT pk___migrations_key_management PRIMARY KEY (migration_id)
	)`,
	`CREATE TABLE keys (
		id text NOT NULL,
		body text NOT NULL,
		created_at timestamp with time zone NOT NULL,
		deleted_at timestamp with time zone NULL,
		CONSTRAINT pk_keys PRIMARY KEY (id)
	)`,
	`INSERT INTO __migrations_key_management (migration_id, product_version)
	 VALUES ('20220810145700_InitialCreate', '6.0.7')`,
}

// seededKey is a row written straight into the table, as the .NET service
// would have.
type seededKey struct {
	ID        string
	Body      string
	CreatedAt time.Time
	Deleted   bool
}

// seed describes the rows an EF-shaped database is filled with, relative to
// now: old keys outside the 7 day window, recent keys inside it, and soft
// deleted keys in both.
func seedRows(now time.Time) []seededKey {
	var rows []seededKey
	add := func(n int, age time.Duration, deleted bool) {
		for i := 0; i < n; i++ {
			created := now.Add(-age).Add(-time.Duration(i) * time.Minute)
			rows = append(rows, seededKey{
				ID:        "key_" + ulid.MustNew(ulid.Timestamp(created), ulid.DefaultEntropy()).String(),
				Body:      fmt.Sprintf("-----BEGIN PUBLIC KEY-----\nseed-%v-%d\n-----END PUBLIC KEY-----", age, i),
				CreatedAt: created,
				Deleted:   deleted,
			})
		}
	}
	add(400, 400*24*time.Hour, false) // over a year old
	add(200, 8*24*time.Hour, false)   // just outside the window
	add(30, 6*24*time.Hour, false)    // inside the window
	add(20, time.Hour, false)         // recent
	add(5, 2*time.Hour, true)         // recent but soft deleted
	add(5, 30*24*time.Hour, true)     // old and soft deleted

	return rows
}

// newEFDatabase creates a database exactly as the .NET service left
// production, seeded with rows, and returns its config and the rows.
func newEFDatabase(t *testing.T, now time.Time) (config.DBConfig, []seededKey) {
	t.Helper()
	cfg := newDatabase(t)
	conn := openSQL(t, cfg)

	for _, stmt := range efInitialCreate {
		_, err := conn.Exec(stmt)
		require.NoError(t, err)
	}

	rows := seedRows(now)
	tx, err := conn.Begin()
	require.NoError(t, err)
	for _, row := range rows {
		var deletedAt any
		if row.Deleted {
			deletedAt = row.CreatedAt.Add(time.Minute)
		}
		_, err := tx.Exec(`INSERT INTO keys (id, body, created_at, deleted_at) VALUES ($1, $2, $3, $4)`,
			row.ID, row.Body, row.CreatedAt, deletedAt)
		require.NoError(t, err)
	}
	require.NoError(t, tx.Commit())

	return cfg, rows
}

// snapshot captures everything the migrations must leave alone.
type snapshot struct {
	KeysCount     int
	KeysDigest    string
	KeysColumns   []string
	KeysPK        string
	EFRows        []string
	EFColumns     []string
	EFConstraints []string
}

func takeSnapshot(t *testing.T, conn *sql.DB) snapshot {
	t.Helper()
	var s snapshot

	require.NoError(t, conn.QueryRow(`SELECT count(*) FROM keys`).Scan(&s.KeysCount))
	require.NoError(t, conn.QueryRow(`
		SELECT md5(coalesce(string_agg(id || '|' || body || '|' || created_at::text || '|' || coalesce(deleted_at::text, 'null'), E'\n' ORDER BY id), ''))
		FROM keys`).Scan(&s.KeysDigest))
	s.KeysColumns = columns(t, conn, "keys")
	require.NoError(t, conn.QueryRow(`
		SELECT conname || ':' || pg_get_constraintdef(oid) FROM pg_constraint
		WHERE conrelid = 'public.keys'::regclass AND contype = 'p'`).Scan(&s.KeysPK))
	s.EFRows = queryStrings(t, conn, `SELECT migration_id || '|' || product_version FROM __migrations_key_management ORDER BY 1`)
	s.EFColumns = columns(t, conn, "__migrations_key_management")
	s.EFConstraints = queryStrings(t, conn, `
		SELECT conname || ':' || pg_get_constraintdef(oid) FROM pg_constraint
		WHERE conrelid = 'public.__migrations_key_management'::regclass ORDER BY 1`)

	return s
}

func columns(t *testing.T, conn *sql.DB, table string) []string {
	t.Helper()

	return queryStrings(t, conn, `
		SELECT column_name || ' ' || data_type || ' ' || is_nullable || ' ' || coalesce(column_default, '')
		FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name = '`+table+`'
		ORDER BY ordinal_position`)
}

func queryStrings(t *testing.T, conn *sql.DB, query string) []string {
	t.Helper()
	rows, err := conn.Query(query)
	require.NoError(t, err)
	defer rows.Close()

	var out []string
	for rows.Next() {
		var s string
		require.NoError(t, rows.Scan(&s))
		out = append(out, s)
	}
	require.NoError(t, rows.Err())

	return out
}

type indexState struct {
	Exists bool
	Valid  bool
	Def    string
}

func createdAtIndex(t *testing.T, conn *sql.DB) indexState {
	t.Helper()
	var s indexState
	err := conn.QueryRow(`
		SELECT i.indisvalid, pg_get_indexdef(i.indexrelid)
		FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid
		WHERE c.relname = 'idx_keys_created_at'`).Scan(&s.Valid, &s.Def)
	if err == sql.ErrNoRows {
		return s
	}
	require.NoError(t, err)
	s.Exists = true

	return s
}

func migrateVersion(t *testing.T, conn *sql.DB) (int, bool) {
	t.Helper()
	var version int
	var dirty bool
	require.NoError(t, conn.QueryRow(`SELECT version, dirty FROM `+db.MigrationsTable).Scan(&version, &dirty))

	return version, dirty
}

func TestMigrations_OverTheEFDatabase(t *testing.T) {
	cfg, rows := newEFDatabase(t, time.Now().UTC())
	conn := openSQL(t, cfg)

	before := takeSnapshot(t, conn)
	require.Equal(t, len(rows), before.KeysCount)
	require.False(t, createdAtIndex(t, conn).Exists, "the EF schema has no created_at index")

	require.NoError(t, db.MigrateUp(cfg))

	t.Run("no row lost or changed, and the keys table is still EF's", func(t *testing.T) {
		after := takeSnapshot(t, conn)
		assert.Equal(t, before.KeysCount, after.KeysCount)
		assert.Equal(t, before.KeysDigest, after.KeysDigest)
		assert.Equal(t, before.KeysColumns, after.KeysColumns)
		assert.Equal(t, "pk_keys:PRIMARY KEY (id)", after.KeysPK)
	})

	t.Run("EF's history table is untouched", func(t *testing.T) {
		after := takeSnapshot(t, conn)
		assert.Equal(t, []string{"20220810145700_InitialCreate|6.0.7"}, after.EFRows)
		assert.Equal(t, before.EFColumns, after.EFColumns)
		assert.Equal(t, before.EFConstraints, after.EFConstraints)
	})

	t.Run("golang-migrate keeps its own history in a separate table", func(t *testing.T) {
		require.NotEqual(t, db.EFHistoryTable, db.MigrationsTable)
		version, dirty := migrateVersion(t, conn)
		assert.Equal(t, 2, version)
		assert.False(t, dirty)
	})

	t.Run("the created_at index exists and is valid", func(t *testing.T) {
		index := createdAtIndex(t, conn)
		assert.True(t, index.Exists)
		assert.True(t, index.Valid)
		assert.Equal(t, "CREATE INDEX idx_keys_created_at ON public.keys USING btree (created_at)", index.Def)
	})

	t.Run("running the migrations again changes nothing", func(t *testing.T) {
		snap := takeSnapshot(t, conn)
		require.NoError(t, db.MigrateUp(cfg))
		assert.Equal(t, snap, takeSnapshot(t, conn))
		version, dirty := migrateVersion(t, conn)
		assert.Equal(t, 2, version)
		assert.False(t, dirty)
	})

	t.Run("migrating down keeps every key and EF's history; up again restores the index", func(t *testing.T) {
		snap := takeSnapshot(t, conn)
		require.NoError(t, db.MigrateDown(cfg))

		afterDown := takeSnapshot(t, conn)
		assert.Equal(t, snap, afterDown)
		assert.False(t, createdAtIndex(t, conn).Exists)

		require.NoError(t, db.MigrateUp(cfg))
		assert.Equal(t, snap, takeSnapshot(t, conn))
		assert.True(t, createdAtIndex(t, conn).Valid)
	})
}

// On an empty database (a fresh environment) the baseline must create the
// same table EF would have, so the .NET image can still run against it.
func TestMigrations_OnAnEmptyDatabaseCreateEFsTable(t *testing.T) {
	efCfg, _ := newEFDatabase(t, time.Now().UTC())
	efColumns := columns(t, openSQL(t, efCfg), "keys")

	cfg := newDatabase(t)
	require.NoError(t, db.MigrateUp(cfg))
	conn := openSQL(t, cfg)

	assert.Equal(t, efColumns, columns(t, conn, "keys"))
	var pk string
	require.NoError(t, conn.QueryRow(`
		SELECT conname || ':' || pg_get_constraintdef(oid) FROM pg_constraint
		WHERE conrelid = 'public.keys'::regclass AND contype = 'p'`).Scan(&pk))
	assert.Equal(t, "pk_keys:PRIMARY KEY (id)", pk)
	assert.True(t, createdAtIndex(t, conn).Valid)

	var efTables int
	require.NoError(t, conn.QueryRow(`SELECT count(*) FROM information_schema.tables WHERE table_name = $1`, db.EFHistoryTable).Scan(&efTables))
	assert.Zero(t, efTables, "the Go migrations never create EF's history table")
}

// The production migration job runs while the .NET pods keep inserting keys;
// CREATE INDEX CONCURRENTLY must neither block nor lose them.
func TestMigrations_ConcurrentWritesDuringIndexBuild(t *testing.T) {
	cfg, rows := newEFDatabase(t, time.Now().UTC())
	conn := openSQL(t, cfg)

	stop := make(chan struct{})
	written := make(chan int)
	go func() {
		n := 0
		for {
			select {
			case <-stop:
				written <- n
				return
			default:
			}
			_, err := conn.Exec(`INSERT INTO keys (id, body, created_at) VALUES ($1, 'during-migration', now())`, "key_"+ulid.Make().String())
			if err == nil {
				n++
			}
		}
	}()

	require.NoError(t, db.MigrateUp(cfg))
	close(stop)
	n := <-written

	var count int
	require.NoError(t, conn.QueryRow(`SELECT count(*) FROM keys`).Scan(&count))
	assert.Equal(t, len(rows)+n, count)
	assert.True(t, createdAtIndex(t, conn).Valid)
}
