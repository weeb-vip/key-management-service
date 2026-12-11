package commands

import (
	"github.com/spf13/cobra"
)

// The .NET service this replaces is started as `server start` and migrated
// with `db migrate` (and `db archive_keys`), and the deployment's command and
// migration job are written that way. These aliases let the Go image run
// under the existing deployment unchanged, so switching between the two is
// only an image change in either direction.

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "manage the server (compatibility with the .NET CLI)",
}

var serverStartCmd = &cobra.Command{
	Use:   "start",
	Short: "start the GraphQL server (same as serve)",
	RunE:  runServe,
}

var dbCmd = &cobra.Command{
	Use:   "db",
	Short: "manage the database (compatibility with the .NET CLI)",
}

var dbMigrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "run pending migrations (same as migrate up)",
	RunE:  runMigrateUp,
}

var dbArchiveKeysCmd = &cobra.Command{
	Use:   "archive_keys",
	Short: "remove keys older than the retention window (same as archive-keys)",
	RunE:  runArchiveKeys,
}

func init() {
	serverCmd.AddCommand(serverStartCmd)
	rootCmd.AddCommand(serverCmd)

	dbArchiveKeysCmd.Flags().Int("key-ttl-hours", defaultKeyTTLHours, "age in hours past which a key is removed")
	dbCmd.AddCommand(dbMigrateCmd, dbArchiveKeysCmd)
	rootCmd.AddCommand(dbCmd)
}
