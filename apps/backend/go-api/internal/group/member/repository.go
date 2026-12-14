package member

import (
	"context"
	"go-api/internal/group"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type GroupMemberRepository interface {
	JoinGroup(ctx context.Context, member *GroupMember) error
	LeaveGroup(ctx context.Context, groupID uuid.UUID, userID string) error
	FindGroupsByUserID(ctx context.Context, userID string) ([]*GroupMember, error)
	FindGroupByGroupAddress(ctx context.Context, groupAddress string) (*group.Group, error)
}

type groupMemberRepository struct {
	db *bun.DB
}

func NewGroupMemberRepository(db *bun.DB) GroupMemberRepository {
	return &groupMemberRepository{
		db: db,
	}
}

func (r *groupMemberRepository) FindGroupsByUserID(ctx context.Context, userID string) ([]*GroupMember, error) {
	members := []*GroupMember{}
	err := r.db.NewSelect().
		Model(&members).
		Where("user_id = ?", userID).
		Scan(ctx)
	if err != nil {
		return nil, err
	}

	return members, nil
}

func (r *groupMemberRepository) JoinGroup(ctx context.Context, member *GroupMember) error {
	_, err := r.db.NewInsert().
		Model(member).
		Exec(ctx)
	return err
}

func (r *groupMemberRepository) LeaveGroup(ctx context.Context, groupID uuid.UUID, userID string) error {
	_, err := r.db.NewDelete().
		Model((*GroupMember)(nil)).
		Where("group_id = ? AND user_id = ?", groupID, userID).
		Exec(ctx)
	return err
}

func (r *groupMemberRepository) FindGroupByGroupAddress(ctx context.Context, groupAddress string) (*group.Group, error) {
	group := &group.Group{}
	err := r.db.NewSelect().
		Model(group).
		Where("group_address = ?", groupAddress).
		Scan(ctx)
	if err != nil {
		return nil, err
	}

	return group, nil
}
