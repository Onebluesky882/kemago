package member

import (
	"context"
	"go-api/internal/group"

	"github.com/google/uuid"
)

type Service interface {
	JoinGroup(ctx context.Context, member *group.GroupMember) error
	LeaveGroup(ctx context.Context, groupID uuid.UUID, userID string) error
	FindGroupsByUserID(ctx context.Context, userID string) ([]*group.GroupMember, error)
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

func (s *groupMemberService) LeaveGroup(ctx context.Context, groupID uuid.UUID, userID string) error {
	return s.repo.LeaveGroup(ctx, groupID, userID)
}

func (s *groupMemberService) FindGroupsByUserID(ctx context.Context, userID string) ([]*group.GroupMember, error) {
	return s.repo.FindGroupsByUserID(ctx, userID)
}
