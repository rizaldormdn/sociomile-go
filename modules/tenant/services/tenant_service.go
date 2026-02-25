package services

import (
	"context"
	"errors"
	"sociomile/modules/tenant/dto"
	"sociomile/modules/tenant/interfaces"
	"sociomile/modules/tenant/models"
	"sociomile/pkg/events"
	"time"
)

var ErrTenantNotFound = errors.New("tenant not found")

type TenantService struct {
	tenantRepositoryInterface interfaces.TenantRepositoryInterface
	publisher                 events.PublisherInterface
}

func NewTenantService(tenantRepositoryInterface interfaces.TenantRepositoryInterface, publisher events.PublisherInterface) *TenantService {
	return &TenantService{tenantRepositoryInterface: tenantRepositoryInterface, publisher: publisher}
}

func (s *TenantService) Create(ctx context.Context, req dto.CreateTenantRequest) (*dto.TenantResponse, error) {
	tenant := &models.Tenant{
		Name: req.Name,
	}
	if err := s.tenantRepositoryInterface.Create(ctx, tenant); err != nil {
		return nil, err
	}

	s.publisher.Publish(ctx, events.Event{
		TenantID:     tenant.ID,
		EventType:    events.TenantCreated,
		ActorID:      nil,
		ActorRole:    "system",
		ResourceType: "tenant",
		ResourceID:   tenant.ID,
		Payload: map[string]interface{}{
			"name": req.Name,
		},
	})
	return toTenantResponse(*tenant), nil
}

func (s *TenantService) GetAll(ctx context.Context, page, limit int) ([]dto.TenantResponse, int64, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}

	offset := (page - 1) * limit
	tenants, err := s.tenantRepositoryInterface.FindAll(ctx, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.tenantRepositoryInterface.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	var result []dto.TenantResponse
	for _, t := range tenants {
		result = append(result, *toTenantResponse(t))
	}

	return result, total, nil
}

func (s *TenantService) GetByID(ctx context.Context, id uint) (*dto.TenantResponse, error) {
	tenant, err := s.tenantRepositoryInterface.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if tenant == nil {
		return nil, ErrTenantNotFound
	}
	return toTenantResponse(*tenant), nil
}

func toTenantResponse(t models.Tenant) *dto.TenantResponse {
	return &dto.TenantResponse{
		ID:        t.ID,
		Name:      t.Name,
		Status:    t.Status,
		CreatedAt: t.CreatedAt.Format(time.RFC3339),
	}
}
