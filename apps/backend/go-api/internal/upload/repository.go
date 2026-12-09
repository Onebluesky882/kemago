package upload

import (
	"context"
	"fmt"
	"go-api/internal/file"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type Repository interface {
	Create(ctx context.Context, file *file.File) error
	FindByID(ctx context.Context, fileID uuid.UUID) (*file.File, error)
	UpdateStatus(ctx context.Context, fileID uuid.UUID, userID string, status string, publicURL string) error
}

type fileRepository struct {
	db *bun.DB
}

func NewRepository(db *bun.DB) Repository {
	return &fileRepository{
		db: db,
	}
}

func (r *fileRepository) Create(ctx context.Context, file *file.File) error {
	_, err := r.db.NewInsert().
		Model(file).
		Exec(ctx)
	return err
}

func (r *fileRepository) UpdateStatus(ctx context.Context, fileID uuid.UUID, userID string, status string, publicURL string) error {

	result, err := r.db.NewUpdate().
		Model((*file.File)(nil)).
		Set("status = ?", status).
		Set("public_url = ?", publicURL).
		Where("id = ?", fileID).
		Where("user_id = ?", userID).
		Exec(ctx)

	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return fmt.Errorf("file not found")
	}

	return nil
}

func (r *fileRepository) FindByID(ctx context.Context, fileID uuid.UUID) (*file.File, error) {
	file := new(file.File)
	err := r.db.NewSelect().
		Model(file).
		Where("id = ?", fileID).
		Scan(ctx)
	if err != nil {
		return nil, err
	}
	return file, nil
}
