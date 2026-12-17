package groupmember

import (
	"context"
	apperror "go-api/internal/appHandleError"
	"go-api/internal/group"
	"go-api/internal/models"

	"github.com/google/uuid"
)

type Service interface {
	JoinGroup(ctx context.Context, member *models.GroupMember) error
	LeaveGroup(ctx context.Context, groupID uuid.UUID, userID string) error
	FindMyGroups(ctx context.Context, userID string) ([]*models.GroupMember, error)

	CanAccessGroup(ctx context.Context, userID string, groupID uuid.UUID) error

	IsGroupMember(ctx context.Context, userID string, groupID uuid.UUID) (bool, error)
	// PendingMember(ctx context.Context, groupID uuid.UUID, userID []string) error
	// AcceptMember(ctx context.Context, groupID uuid.UUID, userID []string) error
	// RejectMember(ctx context.Context, groupID uuid.UUID, userID []string) error

}

type memberService struct {
	repo  Repository
	group group.Repository
}

func NewService(repo Repository, group group.Repository) Service {
	return &memberService{
		repo:  repo,
		group: group,
	}
}

func (s *memberService) JoinGroup(ctx context.Context, member *models.GroupMember) error {
	member.Status = "pending"
	member.Position = "member"
	return s.repo.JoinGroup(ctx, member)
}

func (s *memberService) PendingMember(ctx context.Context, groupID uuid.UUID, userID string) error {
	// Implementation for pending member logic
	return nil
}

func (s *memberService) LeaveGroup(ctx context.Context, groupID uuid.UUID, userID string) error {
	return s.repo.LeaveGroup(ctx, groupID, userID)
}

func (s *memberService) FindMyGroups(ctx context.Context, userID string) ([]*models.GroupMember, error) {
	return s.repo.FindMyGroups(ctx, userID)
}

func (s *memberService) IsGroupMember(ctx context.Context, userID string, groupID uuid.UUID) (bool, error) {
	return s.repo.GroupAuth(ctx, userID, groupID)
}

func (s *memberService) CanAccessGroup(
	ctx context.Context, userID string, groupID uuid.UUID,
) error {
	currentGroup, err := s.group.GetGroupByID(ctx, groupID)

	if err != nil {
		return err
	}

	if currentGroup.Status != "active" {
		return apperror.ErrGroupUnavailable
	}
	if currentGroup.Visibility == "private" {
		isMember, err := s.repo.GroupAuth(ctx, userID, groupID)
		if err != nil {
			return err
		}
		if !isMember {
			return apperror.ErrGroupUnauthorized
		}
	}
	return nil
}
