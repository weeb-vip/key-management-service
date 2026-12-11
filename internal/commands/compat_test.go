package commands

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The deployment runs the .NET CLI's command lines; each must resolve to the
// same handler as its Go equivalent.
func TestDotNetCommandLinesResolve(t *testing.T) {
	cases := []struct {
		args []string
		want func() interface{}
	}{
		{[]string{"server", "start"}, func() interface{} { return runServe }},
		{[]string{"db", "migrate"}, func() interface{} { return runMigrateUp }},
		{[]string{"db", "archive_keys"}, func() interface{} { return runArchiveKeys }},
		{[]string{"serve"}, func() interface{} { return runServe }},
		{[]string{"migrate", "up"}, func() interface{} { return runMigrateUp }},
	}

	for _, tc := range cases {
		cmd, rest, err := rootCmd.Find(tc.args)
		require.NoError(t, err, tc.args)
		assert.Empty(t, rest, tc.args)
		require.NotNil(t, cmd.RunE, tc.args)
		assert.Equal(t,
			reflect.ValueOf(tc.want()).Pointer(),
			reflect.ValueOf(cmd.RunE).Pointer(),
			"%v runs the wrong handler", tc.args)
	}

	cmd, _, err := rootCmd.Find([]string{"db", "archive_keys"})
	require.NoError(t, err)
	flag := cmd.Flags().Lookup("key-ttl-hours")
	require.NotNil(t, flag)
	assert.Equal(t, "72", flag.DefValue)
}
