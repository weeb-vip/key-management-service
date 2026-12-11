package db

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMigrationsTableIsNotEFs(t *testing.T) {
	assert.NotEqual(t, EFHistoryTable, MigrationsTable)
	assert.NotEqual(t, strings.ToLower(EFHistoryTable), strings.ToLower(MigrationsTable))
}

// Static guards on the migration files; the integration tests run them
// against a real database.
func TestMigrationsAreNonDestructive(t *testing.T) {
	files, err := fs.Glob(migrations, "migrations/*.sql")
	require.NoError(t, err)
	require.NotEmpty(t, files)

	dropTable := regexp.MustCompile(`(?i)\b(drop\s+table|truncate|delete\s+from)\b`)
	concurrently := regexp.MustCompile(`(?i)\bconcurrently\b`)
	for _, file := range files {
		body, err := fs.ReadFile(migrations, file)
		require.NoError(t, err)
		sql := stripComments(string(body))

		assert.NotRegexp(t, dropTable, sql, "%s must not drop or empty a table", file)
		assert.NotContains(t, strings.ToLower(sql), strings.ToLower(EFHistoryTable), "%s must not touch EF's history table", file)

		if concurrently.MatchString(sql) {
			// A multi-statement simple query is one implicit transaction,
			// which CONCURRENTLY refuses to run in.
			assert.Equal(t, 1, strings.Count(strings.TrimSpace(sql), ";"), "%s uses CONCURRENTLY so must hold exactly one statement", file)
			assert.True(t, strings.HasSuffix(strings.TrimSpace(sql), ";"), file)
		}
	}
}

func stripComments(sql string) string {
	var out []string
	for _, line := range strings.Split(sql, "\n") {
		if i := strings.Index(line, "--"); i >= 0 {
			line = line[:i]
		}
		out = append(out, line)
	}

	return strings.Join(out, "\n")
}
