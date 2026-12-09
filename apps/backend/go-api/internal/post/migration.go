package post

import (
	"context"

	"github.com/uptrace/bun"
)


func CreatePostTable(ctx context.Context, db *bun.DB) error{
	_, err := db.NewCreateTable().Model((*Post)(nil)).IfNotExists().Exec(ctx)
	 println("Posts table created successfully")
	return  err
}