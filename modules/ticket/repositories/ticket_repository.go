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

// FindByConversationID mencari ticket berdasarkan conversation ID.
// Dipakai service sebelum create, cek apakah ticket sudah ada.
func (r *TicketRepository) FindByConversationID(ctx context.Context, tenantID, conversationID uint) (*models.Ticket, error) {
	var ticket models.Ticket
	result := r.db.WithContext(ctx).Raw(`
		SELECT id, tenant_id, conversation_id, title, description, status, priority, 
		       assigned_agent_id, created_at, updated_at
		FROM tickets
		WHERE conversation_id = ? AND tenant_id = ?
		LIMIT 1
	`, conversationID, tenantID).Scan(&ticket)

	if result.Error != nil {
		return nil, fmt.Errorf("failed to find ticket: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &ticket, nil
}

// FindAll mengambil semua ticket milik tenant dengan pagination.
func (r *TicketRepository) FindAll(ctx context.Context, tenantID uint, page, limit int) ([]dto.TicketRow, int64, error) {
	offset := (page - 1) * limit

	var total int64
	if err := r.db.WithContext(ctx).Raw(
		`SELECT COUNT(*) FROM tickets WHERE tenant_id = ?`, tenantID,
	).Scan(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count tickets: %w", err)
	}

	var tickets []dto.TicketRow
	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			t.id,
			t.tenant_id,
			t.conversation_id,
			t.title,
			t.description,
			t.status,
			t.priority,
			t.assigned_agent_id,
			t.created_at,
			t.updated_at,
			u.username
		FROM tickets t
		LEFT JOIN users u ON t.assigned_agent_id = u.id
		WHERE t.tenant_id = ?
		ORDER BY t.created_at DESC
		LIMIT ? OFFSET ?
	`, tenantID, limit, offset).Scan(&tickets).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to fetch tickets: %w", err)
	}

	return tickets, total, nil
}

// Create membuat ticket baru dengan memastikan tidak ada duplikasi untuk conversation yang sama.
func (r *TicketRepository) Create(ctx context.Context, ticket *models.Ticket) error {
	tx := r.db.WithContext(ctx).Begin()
	defer func() {
		if rec := recover(); rec != nil {
			tx.Rollback()
		}
	}()

	// SELECT FOR UPDATE: lock row ini agar tidak ada concurrent insert
	// untuk conversation yang sama. Request concurrent harus menunggu
	// transaksi ini selesai sebelum bisa mengecek.
	var existing models.Ticket
	result := tx.Raw(`
		SELECT id FROM tickets 
		WHERE conversation_id = ? AND tenant_id = ? 
		LIMIT 1 FOR UPDATE
	`, ticket.ConversationID, ticket.TenantID).Scan(&existing)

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
		// Fallback: tangkap Duplicate Entry dari MySQL sebagai lapisan keamanan tambahan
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

// UpdateStatus mengubah status ticket.
func (r *TicketRepository) UpdateStatus(ctx context.Context, tenantID, ticketID uint, status string) error {
	result := r.db.WithContext(ctx).Exec(`
		UPDATE tickets
		SET status = ?, updated_at = NOW()
		WHERE id = ? AND tenant_id = ?
	`, status, ticketID, tenantID)

	if result.Error != nil {
		return fmt.Errorf("failed to update ticket status: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return validator.NewNotFoundError("ticket not found")
	}
	return nil
}

// FindByID mencari ticket berdasarkan ID.
func (r *TicketRepository) FindByID(ctx context.Context, tenantID, ticketID uint) (*models.Ticket, error) {
	var ticket models.Ticket
	result := r.db.WithContext(ctx).Raw(`
		SELECT id, tenant_id, conversation_id, title, description, status, priority, 
		       assigned_agent_id, created_at, updated_at
		FROM tickets
		WHERE id = ? AND tenant_id = ?
		LIMIT 1
	`, ticketID, tenantID).Scan(&ticket)

	if result.Error != nil {
		return nil, fmt.Errorf("failed to find ticket: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &ticket, nil
}
