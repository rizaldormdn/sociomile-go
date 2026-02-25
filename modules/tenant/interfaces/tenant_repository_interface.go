package interfaces

import (
	"context"
	"sociomile/modules/tenant/models"
)

type TenantRepositoryInterface interface {
	Create(ctx context.Context, tenant *models.Tenant) error
	Count(ctx context.Context) (int64, error)
	FindAll(ctx context.Context, limit, offset int) ([]models.Tenant, error)
	FindByID(ctx context.Context, id uint) (*models.Tenant, error)
}
