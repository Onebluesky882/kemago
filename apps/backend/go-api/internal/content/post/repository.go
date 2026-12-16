package post

import (
	"context"
	"go-api/internal/models"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type Repository interface {
	Create(ctx context.Context, post *models.Post) error

	GetPostByID(ctx context.Context, userID string, postID uuid.UUID) (*models.Post, error)

	Delete(ctx context.Context, id uuid.UUID) error

	Update(ctx context.Context, id uuid.UUID) error

	GetPostByGroupID(ctx context.Context, groupID uuid.UUID) ([]models.Post, error)
}

type postRepository struct {
	db *bun.DB
}

func NewRepository(db *bun.DB) Repository {
	return &postRepository{
		db: db,
	}
}

func (r *postRepository) Create(ctx context.Context, post *models.Post) error {
	_, err := r.db.NewInsert().
		Model(post).
		Exec(ctx)
	return err
}

func (r *postRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.NewDelete().
		Model((*models.Post)(nil)).
		Where("id = ?", id).
		Exec(ctx)
	return err
}

func (r *postRepository) Update(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.NewUpdate().
		Model((*models.Post)(nil)).
		Where("id = ?", id).
		Exec(ctx)
	return err
}

func (r *postRepository) GetPostByGroupID(ctx context.Context, groupID uuid.UUID) ([]models.Post, error) {
	var posts []models.Post
	err := r.db.NewSelect().Model(&posts).Where("group_id = ? ", groupID).Order("created_at DESC").Scan(ctx)

	if err != nil {
		return nil, err
	}
	return posts, nil
}

func (r *postRepository) GetPostByID(ctx context.Context, userID string, postID uuid.UUID) (*models.Post, error) {
	var posts *models.Post
	err := r.db.NewSelect().Model(&posts).
		Where("userID = ? ", userID).
		Where("id = ?", postID).
		Where("user_id = ?", userID).
		Order("created_at DESC").Scan(ctx)

	if err != nil {
		return nil, err
	}
	return posts, nil
}
