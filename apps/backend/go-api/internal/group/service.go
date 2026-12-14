package group

import (
	"context"
	dberror "go-api/internal/dbResponseError"

	"github.com/google/uuid"
)

type Service interface {
	CreateGroup(ctx context.Context, group *Group) error
	GetGroupByID(ctx context.Context, groupID uuid.UUID) (*Group, error)
	UpdateGroup(ctx context.Context, group *Group) error
	DeleteGroup(ctx context.Context, groupID uuid.UUID) error
	FindGroupByGroupAddress(ctx context.Context, groupAddress string) (*Group, error)
}

type groupService struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &groupService{
		repo: repo,
	}
}

func (s *groupService) CreateGroup(ctx context.Context, group *Group) error {

	id, err := uuid.NewV7()

	if err != nil {
		return err
	}

	group.ID = id

	group.GroupAddress = NormalizeGroupAddress(group.GroupAddress)

	err = s.repo.Create(ctx, group)
	if err != nil {
		return dberror.MapUniqueViolation(err, "groups_group_address_key", ErrGroupAlreadyExists)
	}
	return nil
}

func (s *groupService) GetGroupByID(ctx context.Context, groupID uuid.UUID) (*Group, error) {
	return s.repo.FindByID(ctx, groupID)
}

func (s *groupService) UpdateGroup(ctx context.Context, group *Group) error {
	return s.repo.Update(ctx, group)
}

func (s *groupService) DeleteGroup(ctx context.Context, groupID uuid.UUID) error {
	return s.repo.Delete(ctx, groupID)
}

func (s *groupService) FindGroupByGroupAddress(ctx context.Context, groupAddress string) (*Group, error) {
	_, err := s.repo.FindGroupByGroupAddress(ctx, groupAddress)
	if err != nil {
		return nil, ErrGroupNotFound
	}
	return nil, err
}
