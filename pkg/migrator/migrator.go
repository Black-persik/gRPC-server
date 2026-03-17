package migrator

import (
	"database/sql"
	"embed"
	"fmt"
	"io/fs"

	"github.com/pressly/goose/v3"
)

type Migrator struct {
	db         *sql.DB
	migrations fs.FS
}

func NewMigrator(db *sql.DB, migrations fs.FS) *Migrator {
	return &Migrator{
		db:         db,
		migrations: migrations,
	}
}

func (m *Migrator) Up() error {
	if err := m.setup(); err != nil {
		return fmt.Errorf("setup - up(): %w", err)
	}

	if err := goose.Up(m.db, "."); err != nil {
		return fmt.Errorf("up(): %w", err)
	}
	return nil
}

func (m *Migrator) Down() error {
	if err := m.setup(); err != nil {
		return fmt.Errorf("setup - down(): %w", err)
	}

	if err := goose.Down(m.db, "."); err != nil {
		return fmt.Errorf("down(): %w", err)
	}
	return nil
}

func EmbedMigrations(db *sql.DB, efs embed.FS, dir string) (*Migrator, error) {
	sub, err := fs.Sub(efs, dir) // из migrations/001_init.sql -> 001_init.sql
	if err != nil {
		return nil, fmt.Errorf("embedMigrations() error: %w", err)
	}
	return NewMigrator(db, sub), nil
}

func (m *Migrator) setup() error {
	goose.SetLogger(goose.NopLogger())
	goose.SetTableName("shema_migrations")

	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("migratior - setup(): could not set postgres dialect: %w", err)
	}

	goose.SetBaseFS(m.migrations)
	return nil

}
