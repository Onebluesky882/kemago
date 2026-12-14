package member

import (
	"context"
	"go-api/internal/group"

	"github.com/google/uuid"
)

type Service interface {
	JoinGroup(ctx context.Context, member *group.GroupMember) error
	LeaveGroup(ctx context.Context, groupID uuid.UUID, userID string) error
	FindMyGroups(ctx context.Context, userID string) ([]*group.GroupMember, error)
	// PendingMember(ctx context.Context, groupID uuid.UUID, userID []string) error
	// AcceptMember(ctx context.Context, groupID uuid.UUID, userID []string) error
	// RejectMember(ctx context.Context, groupID uuid.UUID, userID []string) error

}

type groupMemberService struct {
	repo GroupMemberRepository
}

func NewService(repo GroupMemberRepository) Service {
	return &groupMemberService{
		repo: repo,
	}
}

func (s *groupMemberService) JoinGroup(ctx context.Context, member *group.GroupMember) error {
	member.Status = "pending"
	member.Position = "member"
	return s.repo.JoinGroup(ctx, member)
}

func (s *groupMemberService) PendingMember(ctx context.Context, groupID uuid.UUID, userID string) error {
	// Implementation for pending member logic
	return nil
}

func (s *groupMemberService) LeaveGroup(ctx context.Context, groupID uuid.UUID, userID string) error {
	return s.repo.LeaveGroup(ctx, groupID, userID)
}

func (s *groupMemberService) FindMyGroups(ctx context.Context, userID string) ([]*group.GroupMember, error) {
	return s.repo.FindMyGroups(ctx, userID)
}
