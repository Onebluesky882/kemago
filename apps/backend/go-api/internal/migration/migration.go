package migration

import (
	"context"
	"fmt"

	"github.com/uptrace/bun"
)

type Migration struct {
	Version string
	Up      func(context.Context, *bun.Tx) error
}

var migrations = []Migration{
	{
		Version: "001",
		Up:      CreateTables,
	},
	{
		Version: "002",
		Up:      CreateCategories,
	},
	{
		Version: "003",
		Up:      UpdateFileColumns,
	},
}

func Run(ctx context.Context, db *bun.DB) error {
	// Create migration history table
	_, err := db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) PRIMARY KEY,
			applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return err
	}
	for _, m := range migrations {
		// Check migration history
		exists, err := db.NewSelect().
			Table("schema_migrations").
			Where("version = ?", m.Version).
			Exists(ctx)
		if err != nil {
			return err
		}
		if exists {
			fmt.Println("Migration skipped:", m.Version)
			continue
		}
		// Begin transaction
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		// Rollback automatically if migration fails
		if err := m.Up(ctx, &tx); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf(
				"migration %s failed: %w",
				m.Version,
				err,
			)
		}
		// Save migration history
		_, err = tx.ExecContext(
			ctx,
			"INSERT INTO schema_migrations (version) VALUES (?)",
			m.Version,
		)
		if err != nil {
			_ = tx.Rollback()
			return err
		}
		// Commit transaction
		if err := tx.Commit(); err != nil {
			return err
		}
		fmt.Println("Migration completed:", m.Version)
	}
	return nil

}
