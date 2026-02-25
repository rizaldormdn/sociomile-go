package interfaces

import (
	"context"
	"sociomile/modules/ticket/dto"
	"sociomile/modules/ticket/models"
)

type TicketRepositoryInterface interface {
	FindByConversationID(ctx context.Context, tenantID, conversationID uint) (*models.Ticket, error)
	FindByID(ctx context.Context, tenantID, ticketID uint) (*models.Ticket, error)
	FindAll(ctx context.Context, tenantID uint, page, limit int) ([]dto.TicketRow, int64, error)
	Create(ctx context.Context, ticket *models.Ticket) error
	UpdateStatus(ctx context.Context, tenantID, ticketID uint, status string) error
}
