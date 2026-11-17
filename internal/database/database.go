// Package database opens the application database and owns every decision
// that depends on which database is in use.
//
// This is the only package that knows the difference between SQLite and
// Postgres. Feature packages receive a *bun.DB and write portable queries.
package database

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/alexedwards/scs/postgresstore"
	"github.com/alexedwards/scs/sqlite3store"
	"github.com/alexedwards/scs/v2"
	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" database/sql driver
	"github.com/pressly/goose/v3"
	"github.com/riverqueue/river/riverdriver"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/riverqueue/river/riverdriver/riversqlite"
	"github.com/riverqueue/river/rivermigrate"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	_ "modernc.org/sqlite" // registers the "sqlite" database/sql driver
)

//go:embed migrations
var migrations embed.FS

// sqlitePragmas are applied to every SQLite connection. WAL mode lets reads
// run alongside a write, busy_timeout waits instead of failing on a lock, and
// SQLite leaves foreign keys off unless asked.
var sqlitePragmas = []string{
	"_pragma=journal_mode(WAL)",
	"_pragma=busy_timeout(5000)",
	"_pragma=foreign_keys(1)",
	"_pragma=synchronous(NORMAL)",
	"_txlock=immediate",
}

// Open connects to the database named by url and checks that it is
// reachable. A url starting with postgres:// or postgresql:// opens Postgres;
// anything else is treated as a SQLite DSN such as "file:storage/app.db".
func Open(ctx context.Context, url string) (*bun.DB, error) {
	var (
		db  *bun.DB
		err error
	)

	if isPostgresURL(url) {
		db, err = openPostgres(url)
	} else {
		db, err = openSQLite(url)
	}

	if err != nil {
		return nil, err
	}

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return db, nil
}

func isPostgresURL(url string) bool {
	return strings.HasPrefix(url, "postgres://") || strings.HasPrefix(url, "postgresql://")
}

func openPostgres(url string) (*bun.DB, error) {
	sqldb, err := sql.Open("pgx", url)

	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}

	return bun.NewDB(sqldb, pgdialect.New()), nil
}

func openSQLite(dsn string) (*bun.DB, error) {
	if err := ensureSQLiteDir(dsn); err != nil {
		return nil, err
	}

	sep := "?"

	if strings.Contains(dsn, "?") {
		sep = "&"
	}

	sqldb, err := sql.Open("sqlite", dsn+sep+strings.Join(sqlitePragmas, "&"))
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	// SQLite allows one writer at a time. A single connection serializes all
	// access in Go instead of surfacing SQLITE_BUSY errors, and is what
	// River's SQLite driver recommends.
	sqldb.SetMaxOpenConns(1)

	return bun.NewDB(sqldb, sqlitedialect.New()), nil
}

// ensureSQLiteDir creates the directory holding a file-based SQLite database.
func ensureSQLiteDir(dsn string) error {
	path := strings.TrimPrefix(dsn, "file:")
	path, _, _ = strings.Cut(path, "?")
	if path == "" || strings.HasPrefix(path, ":memory:") {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create sqlite directory: %w", err)
	}
	return nil
}

// IsPostgres reports whether db is a Postgres database.
func IsPostgres(db *bun.DB) bool {
	return db.Dialect().Name() == dialect.PG
}

// Migrate applies the application's migrations, then River's.
func Migrate(ctx context.Context, db *bun.DB) error {
	gooseDialect, dir := goose.DialectSQLite3, "migrations/sqlite"
	if IsPostgres(db) {
		gooseDialect, dir = goose.DialectPostgres, "migrations/postgres"
	}

	fsys, err := fs.Sub(migrations, dir)
	if err != nil {
		return fmt.Errorf("open migrations: %w", err)
	}
	provider, err := goose.NewProvider(gooseDialect, db.DB, fsys)
	if err != nil {
		return fmt.Errorf("create migration provider: %w", err)
	}
	if _, err := provider.Up(ctx); err != nil && !errors.Is(err, goose.ErrNoNextVersion) {
		return fmt.Errorf("apply migrations: %w", err)
	}

	migrator, err := rivermigrate.New(RiverDriver(db), nil)
	if err != nil {
		return fmt.Errorf("create river migrator: %w", err)
	}
	if _, err := migrator.Migrate(ctx, rivermigrate.DirectionUp, nil); err != nil {
		return fmt.Errorf("apply river migrations: %w", err)
	}
	return nil
}

// RiverDriver returns the River job-queue driver for db.
func RiverDriver(db *bun.DB) riverdriver.Driver[*sql.Tx] {
	if IsPostgres(db) {
		return riverdatabasesql.New(db.DB)
	}
	return riversqlite.New(db.DB)
}

// SessionStore returns the session store for db.
func SessionStore(db *bun.DB) scs.Store {
	if IsPostgres(db) {
		return postgresstore.New(db.DB)
	}
	return sqlite3store.New(db.DB)
}
