package interfaces

import (
	"context"
	"sociomile/modules/conversation/dto"
	"sociomile/modules/conversation/models"
	"time"
)

type ConversationRepositoryInterface interface {
	FindAll(ctx context.Context, tenantID, userID uint, filter dto.ConversationListRequest, role string) ([]dto.ConversationRow, int64, error)
	FindByID(ctx context.Context, tenantID, id uint) (*dto.ConversationDetail, error)
	FindMessages(ctx context.Context, conversationID uint) ([]models.Message, error)
	CreateMessage(ctx context.Context, message *models.Message) error
	AgentReply(ctx context.Context, conversationID, agentID uint, message string) (*models.Message, error)
	AssignAgent(ctx context.Context, tenantID, conversationID, agentID uint) error
	UpdateStatus(ctx context.Context, tenantID, conversationID uint, status string) error
	MarkAsRead(ctx context.Context, tenantID, conversationID uint) error
	UpdateLastMessageAt(ctx context.Context, tenantID, conversationID uint, lastMessageAt time.Time) error
}
