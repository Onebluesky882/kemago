package postimage

import (
	"context"
	"go-api/internal/models"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type Repository interface {
	Create(ctx context.Context, images []*PostImage) error
	GetFileByID(ctx context.Context, fileID uuid.UUID) (*models.File, error)
}

type postRepository struct {
	db *bun.DB
}

func NewRepository(db *bun.DB) Repository {
	return &postRepository{
		db: db,
	}
}

func (r *postRepository) Create(ctx context.Context, images []*PostImage) error {
	_, err := r.db.
		NewInsert().
		Model(&images).
		Exec(ctx)

	return err
}

func (r *postRepository) GetFileByID(ctx context.Context, fileID uuid.UUID) (*models.File, error) {
	file := new(models.File)

	err := r.db.NewSelect().
		Model(file).
		Where("id = ?", fileID).
		Scan(ctx)

	if err != nil {
		return nil, err
	}
	return file, nil
}
