package mysql

import (
	"context"
	"embed"
	"fmt"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

type migration struct {
	version string
	file    string
}

var migrations = []migration{{version: "001", file: "migrations/001_create_cars.sql"}}

// ApplyMigrations manages the schema and its version history on the master.
func (p *Pools) ApplyMigrations(ctx context.Context) error {
	db := p.master
	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version VARCHAR(32) NOT NULL PRIMARY KEY,
		applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	) ENGINE=InnoDB`); err != nil {
		return fmt.Errorf("create migration table: %w", err)
	}

	for _, item := range migrations {
		var exists bool
		err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version = ?)`, item.version).Scan(&exists)
		if err != nil {
			return fmt.Errorf("check migration %s: %w", item.version, err)
		}
		if exists {
			continue
		}

		contents, err := migrationFiles.ReadFile(item.file)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", item.version, err)
		}
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("begin migration %s: %w", item.version, err)
		}
		if _, err := tx.ExecContext(ctx, string(contents)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("apply migration %s: %w", item.version, err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations (version) VALUES (?)`, item.version); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("record migration %s: %w", item.version, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %s: %w", item.version, err)
		}
	}
	return nil
}
