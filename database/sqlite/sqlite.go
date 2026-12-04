// Package sqlite implements the migration.Provider for SQLite.
package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"

	"github.com/MMaZX/goforge/migration"
)

// Provider is the SQLite migration.Provider: it owns the connection pool and
// knows how to lock, store history and run DDL transactionally.
type Provider struct {
	pool *sql.DB
}

// Open connects to a SQLite database (a file path DSN, optionally prefixed
// with "file:", or ":memory:") and verifies the connection.
//
// WAL journaling, a busy timeout and foreign keys are enabled through DSN
// query parameters rather than a PRAGMA exec after connecting: those PRAGMAs
// are per-connection state, and database/sql's pool can silently open more
// than one physical connection, so a PRAGMA run once after Open would not
// reliably apply to every connection the pool later hands out. DSN
// parameters are applied by the driver to every connection it opens.
func Open(ctx context.Context, dsn string) (*Provider, error) {
	path, _, _ := strings.Cut(strings.TrimPrefix(dsn, "file:"), "?")
	if err := ensureParentDir(path); err != nil {
		return nil, fmt.Errorf("sqlite: %w", err)
	}

	pool, err := sql.Open("sqlite", withDefaultPragmas(dsn, path))
	if err != nil {
		return nil, fmt.Errorf("sqlite: opening connection: %w", err)
	}
	if err := pool.PingContext(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("sqlite: connecting: %w", err)
	}
	return &Provider{pool: pool}, nil
}

// ensureParentDir creates the directory a file-based DSN lives in, so a
// fresh project's first `goforge migrate up` doesn't fail just because
// ./data (or wherever the .env points) doesn't exist yet. In-memory and
// temporary databases are left alone.
func ensureParentDir(path string) error {
	if path == "" || path == ":memory:" {
		return nil
	}
	dir := filepath.Dir(path)
	if dir == "." || dir == "" {
		return nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("creating %s: %w", dir, err)
	}
	return nil
}

// withDefaultPragmas fills in journal_mode=WAL, a busy_timeout and
// foreign_keys=on unless the caller's DSN already sets them, using the
// modernc.org/sqlite shorthand query keys. WAL is skipped for in-memory
// databases, where SQLite always uses an in-memory journal regardless.
func withDefaultPragmas(dsn, path string) string {
	base, query, _ := strings.Cut(dsn, "?")
	values, err := url.ParseQuery(query)
	if err != nil {
		values = url.Values{}
	}

	setDefault := func(value, key string, aliases ...string) {
		if values.Has(key) {
			return
		}
		for _, alias := range aliases {
			if values.Has(alias) {
				return
			}
		}
		values.Set(key, value)
	}

	if path != ":memory:" {
		setDefault("WAL", "_journal_mode", "_journal")
	}
	setDefault("5000", "_busy_timeout", "_timeout")
	setDefault("on", "_foreign_keys", "_fk")
	// Without this, time.Time values (applied_at, the lock's locked_at) are
	// written with time.Time.String(), which embeds a "m=+0.002716831"
	// monotonic-clock reading in the stored text — not a format the driver
	// itself can parse back on Scan. "sqlite" writes a plain, sortable
	// "2006-01-02 15:04:05.999999999-07:00" instead.
	setDefault("sqlite", "_time_format")

	return base + "?" + values.Encode()
}

// DB returns the migration.DB the engine should use. The concrete value
// also implements migration.TxCapableDB, which NewEngine detects since this
// provider reports SupportsTransactionalDDL() == true.
func (p *Provider) DB() migration.DB { return &db{p.pool} }

// Close releases the underlying connection pool.
func (p *Provider) Close() error { return p.pool.Close() }

func (p *Provider) Name() string                   { return "sqlite" }
func (p *Provider) SupportsTransactionalDDL() bool { return true }

func (p *Provider) Locker(migration.DB) migration.Locker {
	return &tableLocker{pool: p.pool}
}

func (p *Provider) History() migration.HistoryStore {
	return historyStore{}
}

// db adapts *sql.DB to migration.TxCapableDB, exactly like the postgres
// provider: *sql.DB already satisfies migration.DB through its embedded
// methods, it only needs BeginTx to return migration.Tx instead of the
// concrete *sql.Tx.
type db struct {
	*sql.DB
}

func (d *db) BeginTx(ctx context.Context, opts *sql.TxOptions) (migration.Tx, error) {
	tx, err := d.DB.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return tx, nil
}
