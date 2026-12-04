package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	sqlite3 "modernc.org/sqlite"
	sqlite3lib "modernc.org/sqlite/lib"
)

const lockTableName = "goforge_migrations_lock"

// tableLocker serializes migration runs using a single sentinel row: SQLite
// has no server-side, session-scoped advisory lock like PostgreSQL's
// pg_advisory_lock or MariaDB's GET_LOCK, so Lock/Unlock instead insert and
// delete a row guarded by a primary key. Unlike the other providers this
// does not hold a connection or transaction open for the lock's lifetime —
// SQLite allows only one writer transaction at a time for the whole
// database, so holding one here would deadlock against the engine's own
// migration transactions running on other connections from the same pool.
//
// This is best-effort: unlike a session-scoped lock, a row left behind by a
// process that crashes mid-migration is not released automatically. That
// matches SQLite's usual deployment as an embedded, single-process
// database, where concurrent goforge runs against the same file are
// already the caller's responsibility to avoid.
type tableLocker struct {
	pool *sql.DB
}

func (l *tableLocker) Lock(ctx context.Context) error {
	if _, err := l.pool.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS `+lockTableName+` (
			id         INTEGER PRIMARY KEY CHECK (id = 1),
			locked_at  DATETIME NOT NULL
		)`); err != nil {
		return fmt.Errorf("sqlite: ensuring lock table: %w", err)
	}

	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		_, err := l.pool.ExecContext(ctx, `INSERT INTO `+lockTableName+` (id, locked_at) VALUES (1, ?)`, time.Now())
		if err == nil {
			return nil
		}
		if !isConstraintError(err) {
			return fmt.Errorf("sqlite: acquiring lock: %w", err)
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("sqlite: waiting for lock: %w", ctx.Err())
		case <-ticker.C:
		}
	}
}

func (l *tableLocker) Unlock(ctx context.Context) error {
	if _, err := l.pool.ExecContext(ctx, `DELETE FROM `+lockTableName+` WHERE id = 1`); err != nil {
		return fmt.Errorf("sqlite: releasing lock: %w", err)
	}
	return nil
}

// isConstraintError reports whether err is the primary-key violation Lock
// expects when another process (or goroutine) already holds the sentinel
// row; any other error is a real failure and must not be retried away.
func isConstraintError(err error) bool {
	var sqliteErr *sqlite3.Error
	if !errors.As(err, &sqliteErr) {
		return false
	}
	return sqliteErr.Code()&0xff == sqlite3lib.SQLITE_CONSTRAINT
}
