package migration

import (
	"context"

	"github.com/uptrace/bun"
)

func UpdateFileColumns(ctx context.Context, tx *bun.Tx) error {

	// Add Column: public_url
	_, err := tx.ExecContext(ctx, `
		ALTER TABLE files
		ADD COLUMN IF NOT EXISTS public_url TEXT
	`)
	if err != nil {
		return err
	}

	return nil
}
