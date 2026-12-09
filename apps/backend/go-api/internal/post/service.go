package post

import (
	"context"

	"github.com/google/uuid"
)

type Service interface {
	CreatePost(ctx context.Context, userID string, content *string) (*Post, error)
}

type postService struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &postService{
		repo: repo,
	}
}

func (u *postService) CreatePost(ctx context.Context, userID string, content *string) (*Post, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	post := &Post{
		ID:      id,
		UserID:  userID,
		Content: content,
	}

	err = u.repo.Create(ctx, post)
	if err != nil {
		return nil, err
	}

	return post, nil
}
