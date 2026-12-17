package migration

import (
	"context"

	"go-api/internal/category"

	"go-api/internal/models"

	"github.com/uptrace/bun"
)

func CreateTables(ctx context.Context, tx *bun.Tx) error {

	models := []any{
		// Base
		(*category.Category)(nil),
		(*models.File)(nil),

		// Group
		(*models.Group)(nil),
		(*models.GroupMember)(nil),

		// Content
		(*models.Post)(nil),
		(*models.PostImage)(nil),
		(*models.Video)(nil),
		(*models.Comment)(nil),
		(*models.Reaction)(nil),
		(*models.Story)(nil),
		(*models.UserFollow)(nil),
		(*models.UserSetting)(nil),
		(*models.Location)(nil),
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
