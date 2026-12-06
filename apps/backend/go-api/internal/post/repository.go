package post

import (
	"context"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type Repository interface {
	Create(ctx context.Context, post *Post) error
	FindByID(ctx context.Context, id uuid.UUID) (*Post, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type postRepository struct {
	db *bun.DB
}

func NewRepository(db *bun.DB) Repository {
	return &postRepository{
		db: db,
	}
}

func (r *postRepository) Create(ctx context.Context, post *Post) error {
	_, err := r.db.NewInsert().
		Model(post).
		Exec(ctx)
	return err
}

func (r *postRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.NewDelete().
		Model((*Post)(nil)).
		Where("id = ?", id).
		Exec(ctx)
	return err
}

func (r *postRepository) FindByID(ctx context.Context, id uuid.UUID) (*Post, error) {
	post := new(Post)
	err := r.db.NewSelect().
		Model(post).
		Where("id = ?", id).
		Scan(ctx)

	if err != nil {
		return nil, err
	}

	return post, nil
}
