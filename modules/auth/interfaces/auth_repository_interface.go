package interfaces

import (
	"context"
	"sociomile/modules/auth/dto"
	"sociomile/modules/auth/models"
)

type AuthRepositoryInterface interface {
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	FindAgent(ctx context.Context, tenantID uint) ([]dto.UserAgentData, error)
	FindUserByID(ctx context.Context, userID uint) (*models.User, error)
	FindRefreshToken(ctx context.Context, token string) (*models.RefreshToken, error)

	Create(ctx context.Context, user *models.User) error
	CreateRefreshToken(ctx context.Context, refreshToken *models.RefreshToken) error

	DeleteRefreshToken(ctx context.Context, token string) error
	DeleteAllRefreshToken(ctx context.Context, userID uint) error
}
