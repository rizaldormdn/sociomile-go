package repositories

import (
	"context"
	"fmt"
	"sociomile/modules/channel/dto"
	conversationModel "sociomile/modules/conversation/models"
	customerModel "sociomile/modules/customer/models"
	"time"

	"gorm.io/gorm"
)

type ChannelRepository struct {
	db *gorm.DB
}

func NewChannelRepository(db *gorm.DB) *ChannelRepository {
	return &ChannelRepository{db: db}
}

// FindOrCreateCustomer mencari atau membuat customer dalam satu transaksi atomik.
//
// IDENTITAS CUSTOMER = tenant_id + external_id + channel
// Ketiga field ini wajib ada di WHERE dan di UNIQUE KEY DDL agar tidak ada
// false conflict antar platform yang kebetulan punya external_id sama.
// SELECT FOR UPDATE mencegah race condition double-create jika 2 webhook
// dari customer yang sama datang hampir bersamaan.
func (r *ChannelRepository) FindOrCreateCustomer(ctx context.Context, tenantID uint, req dto.WebhookRequest) (*customerModel.Customer, error) {
	tx := r.db.WithContext(ctx).Begin()
	defer func() {
		if rec := recover(); rec != nil {
			tx.Rollback()
		}
	}()

	var customer customerModel.Customer
	result := tx.Raw(`
		SELECT id, tenant_id, external_id, name, channel, created_at, updated_at
		FROM customers
		WHERE tenant_id = ? AND external_id = ? AND channel = ?
		LIMIT 1
		FOR UPDATE
	`, tenantID, req.CustomerExternalID, req.Channel).Scan(&customer)

	if result.Error != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to find customer: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		// Customer belum ada — buat baru
		customer = customerModel.Customer{
			TenantID:   tenantID,
			ExternalID: req.CustomerExternalID,
			Name:       &req.CustomerName,
			Channel:    req.Channel,
		}
		if err := tx.Create(&customer).Error; err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("failed to create customer: %w", err)
		}
	} else if req.CustomerName != "" && (customer.Name == nil || *customer.Name != req.CustomerName) {
		// Customer sudah ada tapi namanya berubah — update nama
		if err := tx.Exec(
			"UPDATE customers SET name = ?, updated_at = ? WHERE id = ?",
			req.CustomerName, time.Now(), customer.ID,
		).Error; err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("failed to update customer name: %w", err) // fix: tambah context di error
		}
		customer.Name = &req.CustomerName
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit: %w", err)
	}
	return &customer, nil
}

// FindOrCreateConversation mencari conversation aktif atau membuat yang baru.
//
// Return ketiga: isNew bool — lebih reliable dari cek CreatedAt di service.
// Service tinggal: if isNew { publish ConversationCreated }
// Tidak ada ambiguitas waktu seperti pendekatan lama (.After(time.Now().Add(-1 * time.Minute))).
//
// WHERE status != 'closed': customer mungkin punya riwayat conversation closed.
// Kita hanya cari yang masih aktif (open/assigned).
//
// Jika conversation sudah ada:
// - last_message_at di-update → conversation bubble ke atas di list
// - unread_count di-increment atomik di DB → tidak ada race condition
//
// SELECT FOR UPDATE mencegah race condition double-create jika 2 pesan
// dari customer yang sama datang hampir bersamaan saat belum ada conversation aktif.
func (r *ChannelRepository) FindOrCreateConversation(ctx context.Context, tenantID, customerID uint) (*conversationModel.Conversation, bool, error) {
	tx := r.db.WithContext(ctx).Begin()
	defer func() {
		if rec := recover(); rec != nil {
			tx.Rollback()
		}
	}()

	var conversation conversationModel.Conversation
	result := tx.Raw(`
		SELECT
			id,
			tenant_id,
			customer_id,
			status,
			assigned_agent_id,
			unread_count,
			last_message_at,
			created_at,
			updated_at
		FROM conversations
		WHERE tenant_id = ? AND customer_id = ? AND status != 'closed'
		LIMIT 1
		FOR UPDATE
	`, tenantID, customerID).Scan(&conversation)

	if result.Error != nil {
		tx.Rollback()
		return nil, false, fmt.Errorf("failed to find conversation: %w", result.Error)
	}

	isNew := false

	if result.RowsAffected == 0 {
		// Tidak ada conversation aktif — buat baru
		conversation = conversationModel.Conversation{
			CustomerID:    customerID,
			Status:        "open",
			TenantID:      tenantID,
			UnreadCount:   1,
			LastMessageAt: time.Now(),
		}
		if err := tx.Create(&conversation).Error; err != nil {
			tx.Rollback()
			return nil, false, fmt.Errorf("failed to create conversation: %w", err)
		}
		isNew = true
	} else {
		// Conversation aktif sudah ada — update timestamp dan increment counter
		now := time.Now()
		if err := tx.Exec(`
			UPDATE conversations
			SET last_message_at = ?, unread_count = unread_count + 1, updated_at = ?
			WHERE id = ?
		`, now, now, conversation.ID).Error; err != nil {
			tx.Rollback()
			return nil, false, fmt.Errorf("failed to update conversation: %w", err)
		}
		// Update struct lokal agar nilai yang di-return akurat
		conversation.LastMessageAt = now
		conversation.UnreadCount += 1
	}

	if err := tx.Commit().Error; err != nil {
		return nil, false, fmt.Errorf("failed to commit transaction: %w", err)
	}
	return &conversation, isNew, nil
}

// CreateMessage menyimpan pesan customer.
func (r *ChannelRepository) CreateMessage(ctx context.Context, message *conversationModel.Message) error {
	return r.db.WithContext(ctx).Create(message).Error
}
