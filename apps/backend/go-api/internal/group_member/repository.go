package groupmember

import (
	"context"
	"database/sql"
	"errors"
	apperror "go-api/internal/appHandleError"
	"go-api/internal/models"

	"go-api/internal/utils"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type Repository interface {
	JoinGroup(ctx context.Context, member *models.GroupMember) error
	LeaveGroup(ctx context.Context, groupID uuid.UUID, userID string) error
	FindMyGroups(ctx context.Context, userID string) ([]*models.GroupMember, error)

	GroupAuth(ctx context.Context, userID string, groupID uuid.UUID) (bool, error)
}

type groupMemberRepository struct {
	db *bun.DB
}

func NewRepository(db *bun.DB) Repository {
	return &groupMemberRepository{
		db: db,
	}
}

func (r *groupMemberRepository) FindMyGroups(ctx context.Context, userID string) ([]*models.GroupMember, error) {
	members := []*models.GroupMember{}
	err := r.db.NewSelect().
		Model(&members).
		Where("user_id = ?", userID).
		Scan(ctx)
	if err != nil {
		return nil, err
	}

	return members, nil
}

func (r *groupMemberRepository) JoinGroup(ctx context.Context, member *models.GroupMember) error {
	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {

		var groupData models.Group

		err := tx.NewSelect().
			Model(&groupData).
			Where("id = ?", member.GroupID).
			Scan(ctx)

		if errors.Is(err, sql.ErrNoRows) {
			return apperror.ErrGroupNotFound
		}

		if err != nil {

			return err
		}

		// Insert GroupMember
		member.ID = utils.NewUUID()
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
		Model((*models.GroupMember)(nil)).
		Where("group_id = ? AND user_id = ?", groupID, userID).
		Exec(ctx)
	return err
}

// group auth
func (r *groupMemberRepository) GroupAuth(ctx context.Context, userID string, groupID uuid.UUID) (bool, error) {

	exists, err := r.db.NewSelect().
		Model((*models.GroupMember)(nil)).
		Where("user_id = ?", userID).
		Where("group_id = ?", groupID).
		Where("status = ?", "active").
		Exists(ctx)
	if err != nil {
		return false, err
	}
	return exists, nil
}
