package member

import (
	"context"
	"errors"
	"go-api/internal/group"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

type Service interface {
	JoinGroup(ctx context.Context, member *GroupMember) error
	LeaveGroup(ctx context.Context, groupID uuid.UUID, userID string) error
	FindGroupsByUserID(ctx context.Context, userID string) ([]*GroupMember, error)
	FindGroupByGroupAddress(ctx context.Context, groupAddress string) (*group.Group, error)
}

type groupMemberService struct {
	repo GroupMemberRepository
}

var ErrGroupAddressNotFound = errors.New("group address not found")

func NewService(repo GroupMemberRepository) Service {
	return &groupMemberService{
		repo: repo,
	}
}

func (s *groupMemberService) JoinGroup(ctx context.Context, member *GroupMember) error {
	return s.repo.JoinGroup(ctx, member)
}

func (s *groupMemberService) LeaveGroup(ctx context.Context, groupID uuid.UUID, userID string) error {
	return s.repo.LeaveGroup(ctx, groupID, userID)
}

func (s *groupMemberService) FindGroupsByUserID(ctx context.Context, userID string) ([]*GroupMember, error) {
	return s.repo.FindGroupsByUserID(ctx, userID)
}

func (s *groupMemberService) FindGroupByGroupAddress(ctx context.Context, groupAddress string) (*group.Group, error) {
	_, err := s.repo.FindGroupByGroupAddress(ctx, groupAddress)
	if err != nil {
		var pgErr *pgconn.PgError
		if pgErr.Code == "23505" &&
			pgErr.ConstraintName == "groups_group_address_key" {
			return nil, ErrGroupAddressNotFound
		}
	}
	return nil, err
}
