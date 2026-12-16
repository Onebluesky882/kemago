package upload

import (
	"context"
	"errors"
	"fmt"

	"go-api/internal/models"
	"go-api/internal/storage"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Service interface {
	CreatePresignedUpload(ctx context.Context, userID string, input CreatePresignUrlRequest) (*UploadResult, error)

	CompleteUpload(
		ctx context.Context,
		userID string,
		fileID uuid.UUID,
	) error
}

type uploadService struct {
	repo Repository
	r2   *storage.R2Service
}

func NewService(repo Repository, r2 *storage.R2Service) Service {
	return &uploadService{
		repo: repo,
		r2:   r2,
	}
}

func (u *uploadService) CreatePresignedUpload(ctx context.Context, userID string, input CreatePresignUrlRequest) (*UploadResult, error) {

	// 1. Generate UUIDv7
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	// 2. Generate storage key

	now := time.Now().UTC()
	year := now.Format("2006")
	month := now.Format("01")
	fileKey := fmt.Sprintf(
		"%s/%s/%s/%s",
		userID,
		year,
		month,
		id.String(),
	)

	// 3.Generate presigned URL
	uploadURL, err := u.r2.PresignPut(ctx, fileKey, input.ContentType)
	if err != nil {
		return nil, err
	}

	// 4. Create file metadata
	file := &models.File{
		ID:          id,
		UserID:      userID,
		FileKey:     fileKey,
		FileName:    input.FileName,
		ContentType: input.ContentType,
		Size:        input.Size,
		Status:      "pending",
	}

	// 5.save metadate to postgressSQL
	err = u.repo.Create(ctx, file)
	if err != nil {
		return nil, err
	}

	// 6. Return result
	return &UploadResult{
		FileID:    id,
		UploadURL: uploadURL,
		FileKey:   fileKey,
	}, nil
}

func (u *uploadService) CompleteUpload(ctx context.Context, userID string, fileID uuid.UUID) error {
	file, err := u.repo.FindByID(ctx, fileID)

	if err != nil {
		return err
	}
	publicURL := strings.TrimSpace(os.Getenv("PUBLIC_URL"))

	if publicURL == "" {
		return errors.New("PUBLIC_URL is not configured")
	}

	publicURL = strings.TrimRight(publicURL, "/") + "/" +

		strings.TrimLeft(file.FileKey, "/")

	err = u.repo.UpdateStatus(
		ctx,
		fileID,
		userID,
		"success",
		publicURL,
	)

	if err != nil {
		return err
	}

	return nil

}
