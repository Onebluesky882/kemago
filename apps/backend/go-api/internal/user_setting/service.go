package usersetting

import (
	"context"
	"go-api/internal/models"
)

type Service interface {
	Create(ctx context.Context, setting *models.UserSetting) error
	GetByUserID(ctx context.Context, userID string) (*models.UserSetting, error)
}

type userSettingService struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &userSettingService{
		repo: repo,
	}
}

func (s *userSettingService) Create(ctx context.Context, setting *models.UserSetting) error {
	return s.repo.Create(ctx, setting)
}

func (s *userSettingService) GetByUserID(ctx context.Context, userID string) (*models.UserSetting, error) {
	return s.repo.GetByUserID(ctx, userID)
}
