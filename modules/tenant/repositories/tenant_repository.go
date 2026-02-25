package repositories

import (
	"context"
	"fmt"
	"sociomile/modules/tenant/models"

	"gorm.io/gorm"
)

type TenantRepository struct {
	db *gorm.DB
}

func NewTenantRepository(db *gorm.DB) *TenantRepository {
	return &TenantRepository{db: db}
}

func (r *TenantRepository) Create(ctx context.Context, tenant *models.Tenant) error {
	return r.db.WithContext(ctx).Create(tenant).Error
}

func (r *TenantRepository) Count(ctx context.Context) (int64, error) {
	var total int64
	if err := r.db.WithContext(ctx).Raw("SELECT COUNT(*) FROM tenants").Scan(&total).Error; err != nil {
		return 0, fmt.Errorf("failed to count tenants: %w", err)
	}
	return total, nil
}

func (r *TenantRepository) FindAll(ctx context.Context, limit, offset int) ([]models.Tenant, error) {
	query := `
		SELECT id, name, status, created_at
		FROM tenants
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`
	var tenants []models.Tenant
	if err := r.db.WithContext(ctx).Raw(query, limit, offset).Scan(&tenants).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch tenants: %w", err)
	}
	return tenants, nil
}

func (r *TenantRepository) FindByID(ctx context.Context, id uint) (*models.Tenant, error) {
	query := `
		SELECT id, name, status, created_at
		FROM tenants
		WHERE id = ?
		LIMIT 1
	`
	var tenant models.Tenant
	result := r.db.WithContext(ctx).Raw(query, id).Scan(&tenant)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to find tenant: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return nil, nil
	}

	return &tenant, nil
}
