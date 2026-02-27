package interfaces

import (
	"context"
	"sociomile/modules/channel/dto"
	conversationModel "sociomile/modules/conversation/models"
	customerModel "sociomile/modules/customer/models"
)

type ChannelRepositoryInterface interface {
	FindOrCreateCustomer(ctx context.Context, tenantID uint, req dto.WebhookRequest) (*customerModel.Customer, error)
	FindOrCreateConversation(ctx context.Context, tenantID, customerID uint) (*conversationModel.Conversation, bool, error)
	CreateMessage(ctx context.Context, message *conversationModel.Message) error
}
