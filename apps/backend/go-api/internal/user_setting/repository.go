package usersetting

import (
	"context"
	"database/sql"
	"go-api/internal/models"
	"time"

	"github.com/uptrace/bun"
)

type Repository interface {
	Create(ctx context.Context, setting *models.UserSetting) error
	GetByUserID(ctx context.Context, userID string) (*models.UserSetting, error)

	Update(ctx context.Context, setting *models.UserSetting) error
}

type userSettingRepository struct {
	db *bun.DB
}

func NewRepository(db *bun.DB) Repository {
	return &userSettingRepository{
		db: db,
	}
}

// create
func (r *userSettingRepository) Create(
	ctx context.Context,
	setting *models.UserSetting,
) error {
	_, err := r.db.
		NewInsert().
		Model(setting).
		Exec(ctx)
	return err
}

// get user by ID
func (r *userSettingRepository) GetByUserID(ctx context.Context, userID string) (*models.UserSetting, error) {
	setting := new(models.UserSetting)
	err := r.db.
		NewSelect().
		Model(setting).
		Where("us.user_id = ?", userID).Scan(ctx)
	if err != nil {
		return nil, err
	}

	return setting, nil
}

// update
func (r *userSettingRepository) Update(ctx context.Context, setting *models.UserSetting) error {
	setting.UpdatedAt = time.Now()
	result, err := r.db.
		NewUpdate().
		Model(setting).
		Column(
			"is_private",
			"username",
			"user_profile",
			"updated_at",
		).
		Where("user_id = ?", setting.UserID).
		Exec(ctx)

	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}
