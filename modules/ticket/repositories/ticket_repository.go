package repositories

import (
	"context"
	"fmt"
	"sociomile/modules/ticket/dto"
	"sociomile/modules/ticket/models"
	"sociomile/pkg/validator"
	"strings"

	"gorm.io/gorm"
)

type TicketRepository struct {
	db *gorm.DB
}

func NewTicketRepository(db *gorm.DB) *TicketRepository {
	return &TicketRepository{db: db}
}

func (r *TicketRepository) FindByConversationID(ctx context.Context, tenantID, conversationID uint) (*models.Ticket, error) {
	var ticket models.Ticket
	query := `
		SELECT id, tenant_id, conversation_id, title, description, status, priority, 
		       assigned_agent_id, created_at, updated_at
		FROM tickets
		WHERE conversation_id = ? AND tenant_id = ?
		LIMIT 1
	`
	result := r.db.WithContext(ctx).Raw(query, conversationID, tenantID).Scan(&ticket)

	if result.Error != nil {
		return nil, fmt.Errorf("failed to find ticket: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &ticket, nil
}

func (r *TicketRepository) FindAll(ctx context.Context, tenantID uint, page, limit int) ([]dto.TicketRow, int64, error) {
	offset := (page - 1) * limit
	var total int64

	countQuery := `SELECT COUNT(*) FROM tickets WHERE tenant_id = ?`
	if err := r.db.WithContext(ctx).Raw(countQuery, tenantID).Scan(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count tickets: %w", err)
	}

	query := `
		SELECT t.id, t.tenant_id, t.conversation_id, t.title, t.description, t.status, 
		       t.priority, t.assigned_agent_id, t.created_at, t.updated_at, u.username
		FROM tickets t
		LEFT JOIN users u ON t.assigned_agent_id = u.id
		WHERE t.tenant_id = ?
		ORDER BY t.created_at DESC
		LIMIT ? OFFSET ?
	`
	var tickets []dto.TicketRow
	if err := r.db.WithContext(ctx).Raw(query, tenantID, limit, offset).Scan(&tickets).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to fetch tickets: %w", err)
	}
	return tickets, total, nil
}

func (r *TicketRepository) Create(ctx context.Context, ticket *models.Ticket) error {
	tx := r.db.WithContext(ctx).Begin()
	defer func() {
		if rec := recover(); rec != nil {
			tx.Rollback()
		}
	}()

	var existing models.Ticket
	checkQuery := `SELECT id FROM tickets WHERE conversation_id = ? AND tenant_id = ? LIMIT 1 FOR UPDATE`
	result := tx.Raw(checkQuery, ticket.ConversationID, ticket.TenantID).Scan(&existing)
	if result.Error != nil {
		tx.Rollback()
		return fmt.Errorf("failed to check existing ticket: %w", result.Error)
	}

	if result.RowsAffected > 0 {
		tx.Rollback()
		return validator.NewConflictError("ticket already exists for this conversation")
	}

	if err := tx.Create(ticket).Error; err != nil {
		tx.Rollback()
		if strings.Contains(err.Error(), "Duplicate entry") {
			return validator.NewConflictError("ticket already exists for this conversation")
		}
		return fmt.Errorf("failed to create ticket: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}

func (r *TicketRepository) UpdateStatus(ctx context.Context, tenantID, ticketID uint, status string) error {
	query := `
		UPDATE tickets
		SET status = ?, updated_at = NOW()
		WHERE id = ? AND tenant_id = ?
	`
	result := r.db.WithContext(ctx).Exec(query, status, ticketID, tenantID)
	if result.Error != nil {
		return fmt.Errorf("failed to update ticket status: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return validator.NewNotFoundError("ticket not found")
	}
	return nil
}

func (r *TicketRepository) FindByID(ctx context.Context, tenantID, ticketID uint) (*models.Ticket, error) {
	var ticket models.Ticket
	query := `
		SELECT id, tenant_id, conversation_id, title, description, status, priority, 
		       assigned_agent_id, created_at, updated_at
		FROM tickets
		WHERE id = ? AND tenant_id = ?
		LIMIT 1
	`
	result := r.db.WithContext(ctx).Raw(query, ticketID, tenantID).Scan(&ticket)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to find ticket: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &ticket, nil
}
