package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/pressly/goose/v3"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/sqlitedialect"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

const databaseFileMode os.FileMode = 0o600

//go:embed migrations/*.sql
var migrationsFS embed.FS

var (
	ErrDeleted  = errors.New("alias is deleted")
	ErrExists   = errors.New("already exists")
	ErrNotFound = errors.New("not found")
)

type Store struct {
	db *bun.DB
}

func Open(ctx context.Context, path string) (*Store, error) {
	// The file holds every user's addresses, so only we may read it, even if it already exists
	file, err := os.OpenFile(path, os.O_CREATE, databaseFileMode)
	if err != nil {
		return nil, fmt.Errorf("create database file %s: %w", path, err)
	}

	err = file.Chmod(databaseFileMode)
	if err != nil {
		_ = file.Close() // the chmod error matters more
		return nil, fmt.Errorf("restrict database file %s: %w", path, err)
	}

	err = file.Close()
	if err != nil {
		return nil, fmt.Errorf("close database file %s: %w", path, err)
	}

	dsn := "file:" + path + "?_pragma=foreign_keys(1)"

	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database %s: %w", path, err)
	}

	// One connection, because SQLite writes one at a time
	sqlDB.SetMaxOpenConns(1)

	err = sqlDB.PingContext(ctx)
	if err != nil {
		_ = sqlDB.Close() // the ping error matters more
		return nil, fmt.Errorf("ping database %s: %w", path, err)
	}

	return &Store{db: bun.NewDB(sqlDB, sqlitedialect.New())}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) Migrate(ctx context.Context) error {
	migrations, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		return fmt.Errorf("find migrations: %w", err)
	}

	provider, err := goose.NewProvider(goose.DialectSQLite3, s.db.DB, migrations)
	if err != nil {
		return fmt.Errorf("create migration provider: %w", err)
	}

	_, err = provider.Up(ctx)
	if err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}

	return nil
}

func hasConstraintCode(err error, code int) bool {
	var sqliteErr *sqlite.Error
	if !errors.As(err, &sqliteErr) {
		return false
	}

	return sqliteErr.Code() == code
}

func isTriggerConstraint(err error) bool {
	return hasConstraintCode(err, sqlite3.SQLITE_CONSTRAINT_TRIGGER)
}

func isUniqueConstraint(err error) bool {
	return hasConstraintCode(err, sqlite3.SQLITE_CONSTRAINT_UNIQUE) ||
		hasConstraintCode(err, sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY)
}
