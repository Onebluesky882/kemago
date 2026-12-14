package migration

import (
	"context"
	"go-api/internal/category"
	"go-api/internal/file"
	"go-api/internal/group"
	"go-api/internal/group/member"
	"go-api/internal/post"

	"github.com/uptrace/bun"
)

func CreateTables(ctx context.Context, tx *bun.Tx) error {
	// File
	if _, err := tx.NewCreateTable().
		Model((*file.File)(nil)).
		IfNotExists().
		Exec(ctx); err != nil {
		return err
	}

	// Post
	if _, err := tx.NewCreateTable().
		Model((*post.Post)(nil)).
		IfNotExists().
		Exec(ctx); err != nil {
		return err
	}

	// Group
	if _, err := tx.NewCreateTable().
		Model((*group.Group)(nil)).
		IfNotExists().
		Exec(ctx); err != nil {
		return err

	}

	// Group Member
	if _, err := tx.NewCreateTable().
		Model((*member.GroupMember)(nil)).
		IfNotExists().
		Exec(ctx); err != nil {
		return err
	}
	if _, err := tx.NewCreateTable().
		Model((*category.Category)(nil)).
		IfNotExists().
		Exec(ctx); err != nil {
		return err
	}

	return nil
}
