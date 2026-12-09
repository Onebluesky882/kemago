package migration

import (
	"context"
	"go-api/internal/group"
	"go-api/internal/post"
	"go-api/internal/upload"

	"github.com/uptrace/bun"
)

func CreateTables(ctx context.Context, tx *bun.Tx) error {
	// File
	if _, err := tx.NewCreateTable().
		Model((*upload.File)(nil)).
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
		Model((*group.GroupMember)(nil)).
		IfNotExists().
		Exec(ctx); err != nil {
		return err
	}

	return nil
}
