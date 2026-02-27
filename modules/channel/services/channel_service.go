package services

import (
	"context"
	"log/slog"
	"sociomile/modules/channel/dto"
	"sociomile/modules/channel/interfaces"
	conversationModel "sociomile/modules/conversation/models"
	"sociomile/pkg/events"
)

type ChannelService struct {
	channelRepositoryInterface interfaces.ChannelRepositoryInterface
	publisher                  events.PublisherInterface
}

func NewChannelService(
	channelRepositoryInterface interfaces.ChannelRepositoryInterface,
	publisher events.PublisherInterface,
) *ChannelService {
	return &ChannelService{
		channelRepositoryInterface: channelRepositoryInterface,
		publisher:                  publisher,
	}
}

func (s *ChannelService) HandleIncomingMessage(ctx context.Context, req dto.WebhookRequest) (*dto.WebhookResponse, error) {
	customer, err := s.channelRepositoryInterface.FindOrCreateCustomer(ctx, req.TenantID, req)
	if err != nil {
		slog.ErrorContext(ctx, "[ChannelService] FindOrCreateCustomer failed", "error", err)
		return nil, err
	}

	conversation, isNew, err := s.channelRepositoryInterface.FindOrCreateConversation(
		ctx, customer.TenantID, customer.ID,
	)
	if err != nil {
		slog.ErrorContext(ctx, "FindOrCreateConversation failed", "error", err)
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
		slog.ErrorContext(ctx, "CreateMessage failed", "error", err)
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

	if isNew {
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
