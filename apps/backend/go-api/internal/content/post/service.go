package post

import (
	"context"
	apperror "go-api/internal/appHandleError"
	"go-api/internal/group"
	groupMember "go-api/internal/group_member"
	"go-api/internal/models"
	"go-api/internal/utils"

	"github.com/google/uuid"
)

type Service interface {
	CreatePost(ctx context.Context, userID string, groupID *uuid.UUID, content *string) (*models.Post, error)

	GetPostByGroupID(ctx context.Context, userID string, groupID uuid.UUID) ([]models.Post, error)

	GetPostByID(ctx context.Context, userID string, postID uuid.UUID) (*models.Post, error)
}

type postService struct {
	repo   Repository
	group  group.Service
	member groupMember.Service
}

func NewService(repo Repository, group group.Service, member groupMember.Service) Service {
	return &postService{
		repo:   repo,
		group:  group,
		member: member,
	}
}

func (u *postService) CreatePost(ctx context.Context, userID string, groupID *uuid.UUID, contentText *string) (*models.Post, error) {

	if groupID != nil {

		// 1. Check Group Access

		if err := u.member.CanAccessGroup(ctx, userID, *groupID); err != nil {
			return nil, err
		}

		// 2. Check Membership

		isMember, err := u.member.IsGroupMember(ctx, userID, *groupID)

		if err != nil {
			return nil, err
		}

		if !isMember {
			return nil, apperror.ErrGroupUnauthorized
		}

	}

	post := &models.Post{
		ID:      utils.NewUUID(),
		UserID:  userID,
		GroupID: groupID,
		Content: contentText,
	}

	err := u.repo.Create(ctx, post)
	if err != nil {
		return nil, err
	}

	return post, nil
}

func (u *postService) GetPostByGroupID(ctx context.Context, userID string, groupID uuid.UUID) ([]models.Post, error) {

	if err := u.member.CanAccessGroup(ctx, userID, groupID); err != nil {
		return nil, err
	}

	return u.repo.GetPostByGroupID(ctx, groupID)
}

func (u *postService) GetPostByID(ctx context.Context, userID string, postID uuid.UUID) (*models.Post, error) {
	return u.repo.GetPostByID(ctx, userID, postID)
}
