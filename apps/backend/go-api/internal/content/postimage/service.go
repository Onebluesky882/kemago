package postimage

import (
	"context"
	"database/sql"
	"errors"
	apperror "go-api/internal/appHandleError"
	"go-api/internal/content/post"
	"go-api/internal/models"
	"go-api/internal/upload"
	"go-api/internal/utils"

	"github.com/google/uuid"
)

type Service interface {
	Create(
		ctx context.Context,
		userID string,
		postID uuid.UUID,
		groupID *uuid.UUID,
		input upload.CreatePresignUrlRequest,
		position int,
	) (*upload.UploadResult, error)

	CompleteUpload(
		ctx context.Context,
		userID string,
		fileID uuid.UUID,
		postID uuid.UUID,
		position int,
	) error
	GetImageByID(ctx context.Context, id uuid.UUID) (*models.File, error)
}

type postImageService struct {
	repo   Repository
	upload upload.Service
	post   post.Service
}

func NewService(repo Repository, upload upload.Service, post post.Service) Service {
	return &postImageService{
		repo:   repo,
		upload: upload,
		post:   post,
	}
}

func (u *postImageService) Create(

	ctx context.Context,

	userID string,

	postID uuid.UUID,

	groupID *uuid.UUID,

	input upload.CreatePresignUrlRequest,

	position int,

) (*upload.UploadResult, error) {

	if position < 1 ||
		input.FileName == "" ||
		input.ContentType == "" ||
		input.Size <= 0 {
		return nil, apperror.ErrBadRequest
	}

	var currentPost *models.Post

	var err error

	// 1. Check Existing Post

	if postID != uuid.Nil {

		currentPost, err = u.post.GetPostByID(
			ctx,
			userID,
			postID,
		)

		if err != nil {

			if !errors.Is(err, sql.ErrNoRows) {
				return nil, err
			}

			// 2. Post Not Found -> Create Draft

			currentPost, err = u.post.CreatePost(
				ctx,
				userID,
				groupID,
				nil,
			)

			if err != nil {
				return nil, err
			}

		}

	} else {

		// 3. No PostID -> Create Draft

		currentPost, err = u.post.CreatePost(
			ctx,
			userID,
			groupID,
			nil,
		)

		if err != nil {

			return nil, err

		}

	}

	// 4. Create Presigned Upload

	result, err := u.upload.CreatePresignedUpload(

		ctx,

		userID,

		input,
	)

	if err != nil {

		return nil, err

	}

	// 5. Attach PostID

	result.PostID = currentPost.ID

	return result, nil

}
func (u *postImageService) CompleteUpload(
	ctx context.Context,
	userID string,
	fileID uuid.UUID,
	postID uuid.UUID,
	position int,
) error {

	// getPostID
	currentPost, err := u.post.GetPostByID(ctx, userID, postID)

	if err != nil {
		return err
	}

	// 1. Verify Post Ownership
	// TODO: ตรวจสอบว่า Post เป็นของ User

	// 2. Complete Upload
	if err := u.upload.CompleteUpload(ctx, userID, fileID); err != nil {
		return err
	}

	// 3. Get File
	file, err := u.repo.GetFileByID(ctx, fileID)
	if err != nil {
		return err
	}

	if file.UserID != userID {
		return apperror.ErrForbidden
	}

	if file.Status != "success" {
		return apperror.ErrBadRequest
	}

	// 4. Create PostImage
	image := &PostImage{
		ID:       utils.NewUUID(),
		PostID:   currentPost.ID,
		FileID:   fileID,
		Position: position,
	}

	return u.repo.Create(ctx, []*PostImage{image})
}

func (u *postImageService) GetImageByID(ctx context.Context, id uuid.UUID) (*models.File, error) {
	return u.repo.GetFileByID(ctx, id)
}
