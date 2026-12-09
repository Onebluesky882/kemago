package migration

import (
	"context"
	"go-api/internal/category"

	"github.com/uptrace/bun"
)

func CreateCategories(ctx context.Context, tx *bun.Tx) error {

	_, err := tx.NewCreateTable().
		Model((*category.Category)(nil)).
		IfNotExists().
		Exec(ctx)
	return err

}
