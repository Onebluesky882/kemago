package group

import (
	"context"
	"go-api/internal/utils"

	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type Repository interface {
	Create(ctx context.Context, group *Group) error
	Update(ctx context.Context, group *Group) error
	Delete(ctx context.Context, groupID uuid.UUID) error
	FindGroupByGroupAddress(ctx context.Context, groupAddress string) (*Group, error)
}

type groupRepository struct {
	db *bun.DB
}

func NewRepository(db *bun.DB) Repository {
	return &groupRepository{
		db: db,
	}
}

func (r *groupRepository) Create(ctx context.Context, group *Group) error {

	return r.db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		// Create Group
		_, err := tx.NewInsert().
			Model(group).
			Exec(ctx)
		if err != nil {
			return err
		}

		// Create Owner

		owner := &GroupMember{
			ID:       utils.NewUUID(),
			GroupID:  group.ID,
			UserID:   group.OwnerID,
			Position: "owner",
			Status:   "active",
		}
		_, err = tx.NewInsert().
			Model(owner).
			Exec(ctx)
		if err != nil {
			return err
		}
		return nil
	})

}

func (r *groupRepository) Update(ctx context.Context, group *Group) error {
	_, err := r.db.NewUpdate().
		Model(group).
		Where("id = ?", group.ID).
		Exec(ctx)
	return err
}

func (r *groupRepository) Delete(ctx context.Context, groupID uuid.UUID) error {
	_, err := r.db.NewDelete().
		Model((*Group)(nil)).
		Where("id = ?", groupID).
		Exec(ctx)
	return err
}

func (r *groupRepository) FindGroupByGroupAddress(ctx context.Context, groupAddress string) (*Group, error) {
	group := &Group{}
	err := r.db.NewSelect().
		Model(group).
		Where("group_address = ?", groupAddress).
		Scan(ctx)
	if err != nil {
		return nil, err
	}

	return group, nil
}
