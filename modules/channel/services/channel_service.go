package services

import (
	"context"
	"log/slog"
	"sociomile/modules/channel/dto"
	"sociomile/modules/channel/interfaces"
	conversationModel "sociomile/modules/conversation/models"
	"sociomile/pkg/events"
	"time"
)

type ChannelService struct {
	channelRepositoryInterface interfaces.ChannelRepositoryInterface
	publisher                  events.PublisherInterface
}

func NewChannelService(channelRepositoryInterface interfaces.ChannelRepositoryInterface, publisher events.PublisherInterface) *ChannelService {
	return &ChannelService{
		channelRepositoryInterface: channelRepositoryInterface,
		publisher:                  publisher,
	}
}

func (s *ChannelService) HandleIncomingMessage(ctx context.Context, req dto.WebhookRequest) (*dto.WebhookResponse, error) {
	customer, err := s.channelRepositoryInterface.FindOrCreateCustomer(ctx, req.TenantID, req)
	if err != nil {
		slog.Error("[ChannelService] FindOrCreateCustomer failed", "error", err)
		return nil, err
	}

	conversation, err := s.channelRepositoryInterface.FindOrCreateConversation(ctx, customer.TenantID, customer.ID)
	if err != nil {
		slog.Error("[ChannelService] FindOrCreateConversation failed", "error", err)
		return nil, err
	}

	message := &conversationModel.Message{
		ConversationID: conversation.ID,
		SenderType:     "customer",
		SenderID:       &customer.ID,
		Message:        req.Message,
		MessageType:    req.MessageType,
		IsRead:         false,
	}

	if err := s.channelRepositoryInterface.CreateMessage(ctx, message); err != nil {
		slog.Error("[ChannelService] CreateMessage failed", "error", err)
		return nil, err
	}

	s.publisher.Publish(ctx, events.Event{
		TenantID:     req.TenantID,
		EventType:    events.WebhookReceived,
		ActorID:      nil,
		ActorRole:    "system",
		ResourceType: "conversation",
		ResourceID:   conversation.ID,
		Payload: map[string]interface{}{
			"customer_id":  customer.ID,
			"channel":      req.Channel,
			"message_type": req.MessageType,
		},
	})

	if conversation.CreatedAt.After(time.Now().Add(-1 * time.Minute)) {
		s.publisher.Publish(ctx, events.Event{
			TenantID:     req.TenantID,
			EventType:    events.ConversationCreated,
			ActorID:      nil,
			ActorRole:    "system",
			ResourceType: "conversation",
			ResourceID:   conversation.ID,
			Payload: map[string]interface{}{
				"customer_id": customer.ID,
				"channel":     req.Channel,
			},
		})
	}

	return &dto.WebhookResponse{
		ConversationID: conversation.ID,
		MessageID:      message.ID,
		Status:         conversation.Status,
	}, nil
}
