//go:build integration

package integration

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/MMaZX/goforge/database/sqlite"
)

func TestSQLiteIntegration(t *testing.T) {
	runSuite(t, harness{
		name:          "sqlite",
		transactional: true,
		start: func(ctx context.Context) (string, func(), error) {
			dsn := filepath.Join(t.TempDir(), "goforge.db")
			return dsn, func() {}, nil
		},
		newProvider: func(ctx context.Context, dsn string) (provider, error) {
			return sqlite.Open(ctx, dsn)
		},
		// A directory can't be opened as a SQLite database file, unlike
		// almost any other string, which SQLite treats as a creatable path.
		invalidDSN: t.TempDir(),
	})
}
