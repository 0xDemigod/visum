// Migration 76 (visum#1318): reindex messages for Katakana width equivalence.
package store

import (
	"context"
	"database/sql"
)

func init() { registerMigration(76, migrate76KatakanaWidth) }

func migrate76KatakanaWidth(ctx context.Context, c *sql.Conn, _ *migrationEnv) error {
	return backfillMessageCJKFTS(ctx, c)
}
