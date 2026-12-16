package group

import (
	"context"
	apperror "go-api/internal/appHandleError"
	dberror "go-api/internal/dbResponseError"

	"go-api/internal/models"

	"github.com/google/uuid"
)

type Service interface {
	CreateGroup(ctx context.Context, group *models.Group) error
	UpdateGroup(ctx context.Context, group *models.Group) error
	DeleteGroup(ctx context.Context, groupID uuid.UUID) error
	FindGroupByGroupAddress(ctx context.Context, groupAddress string) (*models.Group, error)
	GetGroupByID(ctx context.Context, groupID uuid.UUID) (*models.Group, error)
}

type groupService struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &groupService{
		repo: repo,
	}
}

func (s *groupService) CreateGroup(ctx context.Context, group *models.Group) error {

	id, err := uuid.NewV7()

	if err != nil {
		return err
	}

	group.ID = id

	group.GroupAddress = NormalizeGroupAddress(group.GroupAddress)

	err = s.repo.Create(ctx, group)
	if err != nil {
		return dberror.MapUniqueViolation(err, "groups_group_address_key", apperror.ErrGroupAlreadyExists)
	}
	return nil
}

func (s *groupService) UpdateGroup(ctx context.Context, group *models.Group) error {
	return s.repo.Update(ctx, group)
}

func (s *groupService) DeleteGroup(ctx context.Context, groupID uuid.UUID) error {
	return s.repo.Delete(ctx, groupID)
}

func (s *groupService) FindGroupByGroupAddress(ctx context.Context, groupAddress string) (*models.Group, error) {
	_, err := s.repo.FindGroupByGroupAddress(ctx, groupAddress)
	if err != nil {
		return nil, apperror.ErrGroupNotFound
	}
	return nil, err
}

func (s *groupService) GetGroupByID(ctx context.Context, groupID uuid.UUID) (*models.Group, error) {
	return s.repo.GetGroupByID(ctx, groupID)
}
