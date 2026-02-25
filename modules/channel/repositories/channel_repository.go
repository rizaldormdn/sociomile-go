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

func (r *ChannelRepository) FindOrCreateCustomer(ctx context.Context, tenantID uint, req dto.WebhookRequest) (*customerModel.Customer, error) {
	tx := r.db.WithContext(ctx).Begin()
	defer func() {
		if rec := recover(); rec != nil {
			tx.Rollback()
		}
	}()

	var customer customerModel.Customer

	query := `
		SELECT id, tenant_id, external_id, name, channel, created_at, updated_at
		FROM customers
		WHERE tenant_id = ? AND external_id = ? AND channel = ?
		LIMIT 1
		FOR UPDATE
	`
	result := tx.Raw(query, tenantID, req.CustomerExternalID, req.Channel).Scan(&customer)
	if result.Error != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to find customer: %w", result.Error)
	}

	if result.RowsAffected == 0 {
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
		if err := tx.Exec("UPDATE customers SET name = ?, updated_at = ? WHERE id = ?",
			req.CustomerName, time.Now(), customer.ID).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
		customer.Name = &req.CustomerName
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit: %w", err)
	}

	return &customer, nil
}

func (r *ChannelRepository) FindOrCreateConversation(ctx context.Context, tenantID, customerID uint) (*conversationModel.Conversation, error) {
	tx := r.db.WithContext(ctx).Begin()
	defer func() {
		if rec := recover(); rec != nil {
			tx.Rollback()
		}
	}()

	var conversation conversationModel.Conversation

	query := `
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
	`
	result := tx.Raw(query, tenantID, customerID).Scan(&conversation)
	if result.Error != nil {
		tx.Rollback()
		return nil, fmt.Errorf("failed to find conversation: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		conversation = conversationModel.Conversation{
			CustomerID:    customerID,
			Status:        "open",
			TenantID:      tenantID,
			UnreadCount:   1,
			LastMessageAt: time.Now(),
		}
		if err := tx.Create(&conversation).Error; err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("failed to create conversation: %w", err)
		}
	} else {
		now := time.Now()
		updateQuery := `
			UPDATE conversations 
			SET last_message_at = ?, unread_count = unread_count + 1, updated_at = ?
			WHERE id = ?
		`
		if err := tx.Exec(updateQuery, now, now, conversation.ID).Error; err != nil {
			tx.Rollback()
			return nil, fmt.Errorf("failed to update conversation: %w", err)
		}

		conversation.LastMessageAt = now
		conversation.UnreadCount += 1
	}

	if err := tx.Commit().Error; err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return &conversation, nil
}

func (r *ChannelRepository) CreateMessage(ctx context.Context, message *conversationModel.Message) error {
	return r.db.WithContext(ctx).Create(message).Error
}
