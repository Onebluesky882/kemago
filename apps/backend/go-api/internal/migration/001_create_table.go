package migration

import (
	"context"

	"go-api/internal/category"
	"go-api/internal/content"
	"go-api/internal/file"
	"go-api/internal/models"

	"github.com/uptrace/bun"
)

func CreateTables(ctx context.Context, tx *bun.Tx) error {

	models := []any{
		// Base
		(*category.Category)(nil),
		(*file.File)(nil),

		// Group
		(*models.Group)(nil),
		(*models.GroupMember)(nil),

		// Content
		(*content.Post)(nil),
		(*content.Image)(nil),
		(*content.Video)(nil),
		(*content.Comment)(nil),
		(*content.Reaction)(nil),
		(*content.Story)(nil),
	}

	for _, model := range models {
		if _, err := tx.NewCreateTable().
			Model(model).
			IfNotExists().
			Exec(ctx); err != nil {
			return err
		}
	}

	return nil
}
