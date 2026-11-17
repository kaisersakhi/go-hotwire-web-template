// Package testdb gives tests a fresh, migrated database.
package testdb

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/riverqueue/river"
	"github.com/uptrace/bun"

	"example.com/app/internal/database"
)

// New returns a migrated SQLite database in a temporary directory. It is
// closed and deleted when the test ends.
func New(t testing.TB) *bun.DB {
	t.Helper()

	dsn := "file:" + filepath.Join(t.TempDir(), "test.db")
	db, err := database.Open(t.Context(), dsn)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	if err := database.Migrate(t.Context(), db); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}
	return db
}

// Queue returns an insert-only job queue for db: jobs are stored but never
// worked, so tests can assert on what was enqueued.
func Queue(t testing.TB, db *bun.DB) *river.Client[*sql.Tx] {
	t.Helper()

	queue, err := river.NewClient(database.RiverDriver(db), &river.Config{})
	if err != nil {
		t.Fatalf("create job queue: %v", err)
	}
	return queue
}
