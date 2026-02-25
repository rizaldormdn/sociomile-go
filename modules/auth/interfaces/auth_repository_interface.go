package interfaces

import (
	"context"
	"sociomile/modules/auth/models"
)

type AuthRepositoryInterface interface {
	FindByEmailAndTenant(ctx context.Context, email string) (*models.User, error)
	Create(ctx context.Context, user *models.User) error
}
