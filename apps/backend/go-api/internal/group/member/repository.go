package member

import (
	"context"
	"database/sql"
	"errors"
	"go-api/internal/group"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type GroupMemberRepository interface {
	JoinGroup(ctx context.Context, member *group.GroupMember) error
	LeaveGroup(ctx context.Context, groupID uuid.UUID, userID string) error
	FindMyGroups(ctx context.Context, userID string) ([]*group.GroupMember, error)
}

type groupMemberRepository struct {
	db *bun.DB
}

func NewGroupMemberRepository(db *bun.DB) GroupMemberRepository {
	return &groupMemberRepository{
		db: db,
	}
}

func (r *groupMemberRepository) FindMyGroups(ctx context.Context, userID string) ([]*group.GroupMember, error) {
	members := []*group.GroupMember{}
	err := r.db.NewSelect().
		Model(&members).
		Where("user_id = ?", userID).
		Scan(ctx)
	if err != nil {
		return nil, err
	}

	return members, nil
}

func (r *groupMemberRepository) JoinGroup(ctx context.Context, member *group.GroupMember) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {

		var groupData group.Group

		err := tx.NewSelect().
			Model(&groupData).
			Where("id = ?", member.GroupID).
			Scan(ctx)

		if errors.Is(err, sql.ErrNoRows) {
			return group.ErrGroupNotFound
		}

		if err != nil {
			return err
		}

		// Insert GroupMember
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}

		member.ID = id
		_, err = tx.NewInsert().
			Model(member).
			Exec(ctx)

		if err != nil {
			return err
		}

		// Update MemberCount
		_, err = tx.NewUpdate().
			Model(&groupData).
			Set("member_count = member_count + 1").
			Where("id = ?", member.GroupID).
			Exec(ctx)

		if err != nil {
			return err
		}

		return nil
	})
}

func (r *groupMemberRepository) LeaveGroup(ctx context.Context, groupID uuid.UUID, userID string) error {
	_, err := r.db.NewDelete().
		Model((*group.GroupMember)(nil)).
		Where("group_id = ? AND user_id = ?", groupID, userID).
		Exec(ctx)
	return err
}
