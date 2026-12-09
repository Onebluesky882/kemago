package upload

import (
	"context"

	"github.com/uptrace/bun"
)

func CreateFileTable(ctx context.Context, db *bun.DB) error {
	_, err := db.NewCreateTable().Model((*File)(nil)).IfNotExists().Exec(ctx)
	println("Posts table created successfully")
	return err
}
