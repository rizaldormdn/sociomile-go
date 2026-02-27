package repositories

import (
	"context"
	"fmt"
	"sociomile/modules/conversation/dto"
	"sociomile/modules/conversation/models"
	"sociomile/pkg/validator"
	"time"

	"gorm.io/gorm"
)

type ConversationRepository struct {
	db *gorm.DB
}

func NewConversationRepository(db *gorm.DB) *ConversationRepository {
	return &ConversationRepository{db: db}
}

// FindAll mengambil list conversation dengan filter dinamis dan pagination.
func (r *ConversationRepository) FindAll(ctx context.Context, tenantID, userID uint, filter dto.ConversationListRequest, role string) ([]dto.ConversationRow, int64, error) {
	offset := (filter.Page - 1) * filter.Limit

	// Dimulai dari tenant_id
	// WHERE secara dinamis dengan args slice sebagai placeholder.
	// Nilai selalu di-bind via ?, AMAN dari SQL injection karena tidak ada
	// string interpolasi langsung dari input user.
	where := "c.tenant_id = ?"
	args := []interface{}{tenantID}

	if filter.Status != "" {
		where += " AND c.status = ?"
		args = append(args, filter.Status)
	}

	// Agent hanya boleh lihat conversation miliknya
	if role == "agent" {
		where += " AND c.assigned_agent_id = ?"
		args = append(args, userID)
	}

	if role == "admin" && filter.AssignedAgentID != 0 {
		where += " AND c.assigned_agent_id = ?"
		args = append(args, filter.AssignedAgentID)
	}

	// COUNT query terpisah — tidak butuh JOIN, cukup dari tabel conversations
	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM conversations c WHERE %s", where)
	if err := r.db.WithContext(ctx).Raw(countQuery, args...).Scan(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count conversations: %w", err)
	}

	query := fmt.Sprintf(`
		SELECT
			c.id,
			c.tenant_id,
			c.customer_id,
			c.status,
			c.assigned_agent_id,
			c.created_at,
			c.updated_at,
			cs.name,
			cs.channel,
			lm.message                 AS last_message,
			lm.sender_type             AS last_message_sender_type,
			lm.created_at              AS last_message_created_at,
			c.unread_count,
			CASE WHEN t.id IS NOT NULL
				THEN 1 ELSE 0
			END                        AS escalate_to_ticket,
			t.status                   AS ticket_status,
			t.priority                 AS ticket_priority,
			u.username                 AS agent_name
		FROM conversations c
		LEFT JOIN users     u  ON c.assigned_agent_id = u.id
		INNER JOIN customers cs ON cs.id = c.customer_id
		LEFT JOIN (
			-- ROW_NUMBER() untuk ambil tepat 1 last message per conversation
			-- tanpa GROUP BY yang harus agregasi semua row
			SELECT
				conversation_id,
				message,
				sender_type,
				created_at,
				ROW_NUMBER() OVER (
					PARTITION BY conversation_id
					ORDER BY created_at DESC
				) AS rn
			FROM messages
		) lm ON lm.conversation_id = c.id AND lm.rn = 1
		LEFT JOIN tickets t ON t.conversation_id = c.id
		WHERE %s
		ORDER BY ISNULL(c.last_message_at) ASC, c.last_message_at DESC, c.created_at DESC
		LIMIT ? OFFSET ?
	`, where)

	args = append(args, filter.Limit, offset)

	var rows []dto.ConversationRow
	if err := r.db.WithContext(ctx).Raw(query, args...).Scan(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to fetch conversations: %w", err)
	}

	return rows, total, nil
}

// FindByID mengambil detail satu conversation.
func (r *ConversationRepository) FindByID(ctx context.Context, tenantID, id uint) (*dto.ConversationDetail, error) {
	var conversation dto.ConversationDetail
	query := `
	SELECT 
		c.id, 
		c.tenant_id, 
		c.customer_id, 
		c.status, 
		c.assigned_agent_id, 
		c.created_at, 
		c.updated_at,
		cs.name,
		cs.channel,
		CASE WHEN t.id IS NOT NULL THEN 1 ELSE 0 END AS escalate_to_ticket,
		t.status   AS ticket_status,
		t.priority AS ticket_priority,
		u.username
	FROM conversations c
	INNER JOIN customers cs ON c.customer_id = cs.id
	LEFT JOIN tickets   t  ON c.id = t.conversation_id
	LEFT JOIN users     u  ON c.assigned_agent_id = u.id
	WHERE c.id = ? AND c.tenant_id = ?
	LIMIT 1
	`
	result := r.db.WithContext(ctx).Raw(query, id, tenantID).Scan(&conversation)
	if result.Error != nil {
		return nil, fmt.Errorf("failed to find conversation: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, nil
	}
	return &conversation, nil
}

// FindMessages mengambil semua pesan dalam conversation.
func (r *ConversationRepository) FindMessages(ctx context.Context, conversationID uint) ([]models.Message, error) {
	var messages []models.Message
	query := `
		SELECT id, conversation_id, sender_id, sender_type, message, message_type, is_read, created_at
		FROM messages
		WHERE conversation_id = ?
		ORDER BY created_at ASC
	`
	if err := r.db.WithContext(ctx).Raw(query, conversationID).Scan(&messages).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch messages: %w", err)
	}
	return messages, nil
}

// CreateMessage menyimpan pesan baru. Single INSERT — tidak butuh transaksi.
func (r *ConversationRepository) CreateMessage(ctx context.Context, message *models.Message) error {
	return r.db.WithContext(ctx).Create(message).Error
}

// AgentReply menyimpan pesan agent dan update last_message_at dalam satu transaksi.
//
// TIGA LANGKAH ATOMIC:
// 1. SELECT FOR UPDATE — lock conversation, cek status tidak closed
// 2. INSERT pesan baru
// 3. UPDATE last_message_at + updated_at
//
// SELECT FOR UPDATE mencegah race condition:
// jika conversation di-close saat reply sedang diproses,
// request ini menunggu atau gagal dengan pesan yang tepat.
func (r *ConversationRepository) AgentReply(ctx context.Context, conversationID, agentID uint, message string) (*models.Message, error) {
	tx := r.db.WithContext(ctx).Begin()
	defer func() {
		if rec := recover(); rec != nil {
			tx.Rollback()
		}
	}()

	// Lock row dan validasi status dalam transaksi yang sama
	var conv struct{ Status string }
	if err := tx.Raw(
		"SELECT status FROM conversations WHERE id = ? LIMIT 1 FOR UPDATE",
		conversationID,
	).Scan(&conv).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to lock conversation: %w", err)
	}
	if conv.Status == "closed" {
		tx.Rollback()
		return nil, validator.NewConflictError("cannot reply to closed conversation")
	}

	msg := &models.Message{
		ConversationID: conversationID,
		SenderID:       &agentID,
		SenderType:     "agent",
		Message:        message,
		MessageType:    "text",
		IsRead:         true, // pesan agent otomatis dianggap dibaca
	}
	if err := tx.Create(msg).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to create message: %w", err)
	}

	now := time.Now()
	if err := tx.Table("conversations").
		Where("id = ?", conversationID).
		Updates(map[string]interface{}{
			"last_message_at": now,
			"updated_at":      now,
		}).Error; err != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to update conversation: %w", err)
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return msg, nil
}

// AssignAgent menugaskan agent ke conversation dalam satu transaksi atomic.
//
// DUA LANGKAH ATOMIC:
// 1. Validasi agent ada di tenant yang sama (cegah cross-tenant assignment)
// 2. Update conversation: assigned_agent_id + status = 'assigned'
//
// Dibungkus transaksi agar validasi dan update tidak bisa dipisahkan oleh request concurrent.
func (r *ConversationRepository) AssignAgent(ctx context.Context, tenantID, conversationID, agentID uint) error {
	tx := r.db.WithContext(ctx).Begin()
	defer func() {
		if rec := recover(); rec != nil {
			tx.Rollback()
		}
	}()

	// Validasi agent dalam transaksi yang sama
	var agentExists int64
	if err := tx.Table("users").
		Where("id = ? AND tenant_id = ?", agentID, tenantID).
		Count(&agentExists).Error; err != nil || agentExists == 0 {
		tx.Rollback()
		return validator.NewNotFoundError("agent not found in this tenant")
	}

	result := tx.Table("conversations").
		Where("id = ? AND tenant_id = ? AND status != 'closed'", conversationID, tenantID).
		Updates(map[string]interface{}{
			"assigned_agent_id": agentID,
			"status":            "assigned",
			"updated_at":        gorm.Expr("NOW()"),
		})

	if result.Error != nil {
		tx.Rollback()
		return fmt.Errorf("failed to assign agent: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		tx.Rollback()
		return validator.NewConflictError("conversation is closed or not found")
	}

	return tx.Commit().Error
}

// UpdateStatus mengubah status conversation.
func (r *ConversationRepository) UpdateStatus(ctx context.Context, tenantID, conversationID uint, status string) error {
	result := r.db.WithContext(ctx).
		Table("conversations").
		Where("id = ? AND tenant_id = ?", conversationID, tenantID).
		//
		Updates(map[string]interface{}{
			"status":     status,
			"updated_at": gorm.Expr("NOW()"),
		})

	if result.Error != nil {
		return fmt.Errorf("failed to update status: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return validator.NewNotFoundError("conversation not found")
	}

	return nil
}

// MarkAsRead menandai semua pesan customer sebagai dibaca dan reset unread_count.
//
// DUA LANGKAH ATOMIC:
// 1. UPDATE messages.is_read = 1  (tandai pesan satu per satu)
// 2. UPDATE conversations.unread_count = 0  (reset badge di UI)
// Dibungkus transaksi agar kedua langkah terjadi bersamaan, mencegah kondisi di mana pesan sudah ditandai dibaca tapi badge belum reset, atau sebaliknya.
func (r *ConversationRepository) MarkAsRead(ctx context.Context, tenantID, conversationID uint) error {
	tx := r.db.WithContext(ctx).Begin()
	defer func() {
		if rec := recover(); rec != nil {
			tx.Rollback()
		}
	}()

	if err := tx.Exec(`
		UPDATE messages SET is_read = 1
		WHERE conversation_id = ? AND sender_type = 'customer' AND is_read = 0
	`, conversationID).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to mark messages as read: %w", err)
	}

	if err := tx.Exec(`
		UPDATE conversations SET unread_count = 0, updated_at = NOW()
		WHERE id = ? AND tenant_id = ?
	`, conversationID, tenantID).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to reset unread count: %w", err)
	}

	return tx.Commit().Error
}

// UpdateLastMessageAt memperbarui timestamp last_message_at.
// Dipanggil setelah pesan customer masuk via webhook agar conversation bubble ke atas di list
func (r *ConversationRepository) UpdateLastMessageAt(ctx context.Context, tenantID, conversationID uint, lastMessageAt time.Time) error {
	return r.db.WithContext(ctx).
		Table("conversations").
		Where("id = ? AND tenant_id = ?", conversationID, tenantID).
		Updates(map[string]interface{}{
			"last_message_at": lastMessageAt,
			"updated_at":      gorm.Expr("NOW()"),
		}).Error
}
