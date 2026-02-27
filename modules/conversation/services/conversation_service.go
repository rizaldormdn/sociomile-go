package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sociomile/modules/conversation/dto"
	"sociomile/modules/conversation/interfaces"
	"sociomile/pkg/events"
	"sociomile/pkg/validator"
	"time"
)

var (
	ErrConversationNotFound = errors.New("conversation not found")
	ErrConversationClosed   = errors.New("conversation is closed")
	ErrUnauthorized         = errors.New("unauthorized to access this conversation")
	ErrInvalidMessage       = errors.New("invalid message")
)

type ConversationService struct {
	conversationRepositoryInterface interfaces.ConversationRepositoryInterface
	publisher                       events.PublisherInterface
}

func NewConversationService(
	conversationRepositoryInterface interfaces.ConversationRepositoryInterface,
	publisher events.PublisherInterface,
) *ConversationService {
	return &ConversationService{
		conversationRepositoryInterface: conversationRepositoryInterface,
		publisher:                       publisher,
	}
}

func (s *ConversationService) GetAll(
	ctx context.Context,
	tenantID, userID uint,
	filter dto.ConversationListRequest,
	role string,
) ([]dto.ConversationListItem, int64, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 {
		filter.Limit = 10
	}

	if role == "agent" {
		filter.AssignedAgentID = userID
		filter.Status = "assigned"
	}

	slog.InfoContext(ctx, "Fetching conversations",
		"tenant_id", tenantID,
		"user_id", userID,
		"role", role,
		"filter_status", filter.Status,
		"page", filter.Page,
		"limit", filter.Limit,
	)

	rows, total, err := s.conversationRepositoryInterface.FindAll(ctx, tenantID, userID, filter, role)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to fetch conversations", "error", err)
		return nil, 0, fmt.Errorf("get all conversations: %w", err)
	}

	items := make([]dto.ConversationListItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, row.ToListItem())
	}

	slog.InfoContext(ctx, "Conversations fetched successfully",
		"tenant_id", tenantID,
		"total", total,
		"returned", len(items),
	)

	return items, total, nil
}

func (s *ConversationService) GetByID(
	ctx context.Context,
	tenantID, id uint,
) (*dto.ConversationDetailMessage, error) {
	slog.InfoContext(ctx, "Fetching conversation detail",
		"tenant_id", tenantID,
		"conversation_id", id,
	)

	conversation, err := s.conversationRepositoryInterface.FindByID(ctx, tenantID, id)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to find conversation", "error", err)
		return nil, fmt.Errorf("find conversation: %w", err)
	}
	if conversation == nil {
		slog.WarnContext(ctx, "Conversation not found", "conversation_id", id)
		return nil, ErrConversationNotFound
	}

	messages, err := s.conversationRepositoryInterface.FindMessages(ctx, id)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to fetch messages", "error", err)
		return nil, fmt.Errorf("find messages: %w", err)
	}

	result := &dto.ConversationDetailMessage{
		ConversationDetail: *conversation,
		Messages:           make([]dto.MessageResponse, 0, len(messages)),
	}

	for _, m := range messages {
		result.Messages = append(result.Messages, dto.MessageResponse{
			ID:             m.ID,
			ConversationID: m.ConversationID,
			SenderType:     m.SenderType,
			Message:        m.Message,
			CreatedAt:      m.CreatedAt.Format(time.RFC3339),
		})
	}

	slog.InfoContext(ctx, "Conversation detail fetched successfully",
		"conversation_id", id,
		"message_count", len(messages),
	)

	return result, nil
}

func (s *ConversationService) AgentReply(
	ctx context.Context,
	tenantID, conversationID, agentID uint,
	message string,
	actorID uint,
	actorRole string,
) error {
	if message == "" {
		slog.WarnContext(ctx, "Empty message rejected", "agent_id", agentID)
		return validator.NewValidationError("message cannot be empty")
	}
	if agentID == 0 {
		return validator.NewValidationError("agent ID is required")
	}

	slog.InfoContext(ctx, "Agent sending reply",
		"tenant_id", tenantID,
		"conversation_id", conversationID,
		"agent_id", agentID,
		"message_length", len(message),
	)

	conversation, err := s.conversationRepositoryInterface.FindByID(ctx, tenantID, conversationID)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to find conversation", "error", err)
		return fmt.Errorf("find conversation: %w", err)
	}
	if conversation == nil {
		slog.WarnContext(ctx, "Conversation not found", "conversation_id", conversationID)
		return ErrConversationNotFound
	}
	if conversation.Status == "closed" {
		slog.WarnContext(ctx, "Cannot reply to closed conversation", "conversation_id", conversationID)
		return ErrConversationClosed
	}

	// Admin boleh reply conversation mana pun dalam tenant
	// Agent hanya boleh reply conversation yang di-assign ke mereka
	if actorRole != "admin" {
		if conversation.AssignedAgentID == nil || *conversation.AssignedAgentID != agentID {
			slog.WarnContext(ctx, "Unauthorized agent reply attempt",
				"agent_id", agentID,
				"assigned_agent_id", conversation.AssignedAgentID,
			)
			return ErrUnauthorized
		}
	}

	_, err = s.conversationRepositoryInterface.AgentReply(ctx, conversationID, agentID, message)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to send agent reply", "error", err)
		return fmt.Errorf("agent reply: %w", err)
	}

	slog.InfoContext(ctx, "Agent reply sent successfully",
		"conversation_id", conversationID,
		"agent_id", agentID,
	)

	s.publisher.Publish(ctx, events.Event{
		TenantID:     tenantID,
		EventType:    events.ConversationReplied,
		ActorID:      &actorID,
		ActorRole:    actorRole,
		ResourceType: "conversation",
		ResourceID:   conversationID,
		Payload: map[string]interface{}{
			"agent_id":    agentID,
			"message":     message,
			"sender_type": "agent",
		},
	})

	return nil
}

// AssignAgent meng-assign agent ke conversation.
//
// FIX: actorID dan actorRole diterima sebagai parameter eksplisit,
// tidak lagi diambil dari context via middleware.
func (s *ConversationService) AssignAgent(
	ctx context.Context,
	tenantID, conversationID, agentID uint,
	actorID uint,
	actorRole string,
) error {
	slog.InfoContext(ctx, "Assigning agent to conversation",
		"tenant_id", tenantID,
		"conversation_id", conversationID,
		"agent_id", agentID,
	)

	conv, err := s.conversationRepositoryInterface.FindByID(ctx, tenantID, conversationID)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to find conversation", "error", err)
		return fmt.Errorf("find conversation: %w", err)
	}
	if conv == nil {
		return ErrConversationNotFound
	}
	if conv.Status == "closed" {
		return ErrConversationClosed
	}

	if err := s.conversationRepositoryInterface.AssignAgent(ctx, tenantID, conversationID, agentID); err != nil {
		slog.ErrorContext(ctx, "Failed to assign agent", "error", err)
		return fmt.Errorf("assign agent: %w", err)
	}

	slog.InfoContext(ctx, "Agent assigned successfully",
		"conversation_id", conversationID,
		"agent_id", agentID,
	)

	s.publisher.Publish(ctx, events.Event{
		TenantID:     tenantID,
		EventType:    events.ConversationAssigned,
		ActorID:      &actorID,
		ActorRole:    actorRole,
		ResourceType: "conversation",
		ResourceID:   conversationID,
		Payload:      map[string]interface{}{"agent_id": agentID},
	})

	return nil
}

// UpdateStatus mengubah status conversation.
//
// FIX: actorID dan actorRole diterima sebagai parameter eksplisit,
// tidak lagi diambil dari context via middleware.
func (s *ConversationService) UpdateStatus(
	ctx context.Context,
	tenantID, conversationID uint,
	status string,
	actorID uint,
	actorRole string,
) error {
	slog.InfoContext(ctx, "Updating conversation status",
		"tenant_id", tenantID,
		"conversation_id", conversationID,
		"new_status", status,
	)

	conv, err := s.conversationRepositoryInterface.FindByID(ctx, tenantID, conversationID)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to find conversation", "error", err)
		return fmt.Errorf("find conversation: %w", err)
	}
	if conv == nil {
		return ErrConversationNotFound
	}

	if err := s.conversationRepositoryInterface.UpdateStatus(ctx, tenantID, conversationID, status); err != nil {
		slog.ErrorContext(ctx, "Failed to update status", "error", err)
		return fmt.Errorf("update status: %w", err)
	}

	slog.InfoContext(ctx, "Conversation status updated successfully",
		"conversation_id", conversationID,
		"new_status", status,
	)

	s.publisher.Publish(ctx, events.Event{
		TenantID:     tenantID,
		EventType:    events.ConversationStatusChanged,
		ActorID:      &actorID,
		ActorRole:    actorRole,
		ResourceType: "conversation",
		ResourceID:   conversationID,
		Payload:      map[string]interface{}{"status": status},
	})

	return nil
}

func (s *ConversationService) MarkAsRead(
	ctx context.Context,
	tenantID, conversationID uint,
) error {
	slog.InfoContext(ctx, "Marking conversation as read",
		"tenant_id", tenantID,
		"conversation_id", conversationID,
	)

	conv, err := s.conversationRepositoryInterface.FindByID(ctx, tenantID, conversationID)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to find conversation", "error", err)
		return fmt.Errorf("find conversation: %w", err)
	}
	if conv == nil {
		return ErrConversationNotFound
	}

	if err := s.conversationRepositoryInterface.MarkAsRead(ctx, tenantID, conversationID); err != nil {
		slog.ErrorContext(ctx, "Failed to mark as read", "error", err)
		return fmt.Errorf("mark as read: %w", err)
	}

	slog.InfoContext(ctx, "Conversation marked as read",
		"conversation_id", conversationID,
	)

	return nil
}
