package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sociomile/middleware"
	conversationRepositoryInterface "sociomile/modules/conversation/interfaces"
	"sociomile/modules/ticket/dto"
	ticketRepositoryInterface "sociomile/modules/ticket/interfaces"
	"sociomile/modules/ticket/models"
	"sociomile/pkg/events"
)

var (
	ErrTicketAlreadyExists  = errors.New("ticket already exists for this conversation")
	ErrConversationNotFound = errors.New("conversation not found")
	ErrTicketNotFound       = errors.New("ticket not found")
	ErrUnauthorized         = errors.New("unauthorized to perform this action")
)

type TicketService struct {
	ticketRepositoryInterface       ticketRepositoryInterface.TicketRepositoryInterface
	conversationRepositoryInterface conversationRepositoryInterface.ConversationRepositoryInterface
	publisher                       events.PublisherInterface
}

func NewTicketService(
	ticketRepositoryInterface ticketRepositoryInterface.TicketRepositoryInterface,
	conversationRepositoryInterface conversationRepositoryInterface.ConversationRepositoryInterface,
	publisher events.PublisherInterface,
) *TicketService {
	return &TicketService{
		ticketRepositoryInterface:       ticketRepositoryInterface,
		conversationRepositoryInterface: conversationRepositoryInterface,
		publisher:                       publisher,
	}
}

func (s *TicketService) Escalate(
	ctx context.Context,
	tenantID, conversationID, agentID uint,
	req dto.EscalateRequest,
) (*dto.TicketResponse, error) {
	slog.InfoContext(ctx, "Escalating conversation to ticket",
		"tenant_id", tenantID,
		"conversation_id", conversationID,
		"agent_id", agentID,
		"title", req.Title,
		"priority", req.Priority,
	)

	conversation, err := s.conversationRepositoryInterface.FindByID(ctx, tenantID, conversationID)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to find conversation", "error", err)
		return nil, fmt.Errorf("find conversation: %w", err)
	}
	if conversation == nil {
		slog.WarnContext(ctx, "Conversation not found", "conversation_id", conversationID)
		return nil, ErrConversationNotFound
	}

	existing, err := s.ticketRepositoryInterface.FindByConversationID(ctx, tenantID, conversationID)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to check existing ticket", "error", err)
		return nil, fmt.Errorf("check existing ticket: %w", err)
	}
	if existing != nil {
		slog.WarnContext(ctx, "Ticket already exists", "conversation_id", conversationID)
		return nil, ErrTicketAlreadyExists
	}

	ticket := &models.Ticket{
		TenantID:        tenantID,
		ConversationID:  conversationID,
		Title:           req.Title,
		Description:     req.Description,
		Status:          dto.TicketStatusOpen,
		Priority:        req.Priority,
		AssignedAgentID: &agentID,
	}

	if err := s.ticketRepositoryInterface.Create(ctx, ticket); err != nil {
		slog.ErrorContext(ctx, "Failed to create ticket", "error", err)
		return nil, fmt.Errorf("create ticket: %w", err)
	}

	slog.InfoContext(ctx, "Ticket created successfully",
		"ticket_id", ticket.ID,
		"conversation_id", conversationID,
	)

	actorID := middleware.GetUserIDFromContext(ctx)
	actorRole := middleware.GetRoleFromContext(ctx)

	s.publisher.Publish(ctx, events.Event{
		TenantID:     tenantID,
		EventType:    events.ConversationEscalated,
		ActorID:      &actorID,
		ActorRole:    actorRole,
		ResourceType: "conversation",
		ResourceID:   conversationID,
		Payload:      map[string]interface{}{"ticket_id": ticket.ID},
	})

	s.publisher.Publish(ctx, events.Event{
		TenantID:     tenantID,
		EventType:    events.TicketCreated,
		ActorID:      &actorID,
		ActorRole:    actorRole,
		ResourceType: "ticket",
		ResourceID:   ticket.ID,
		Payload: map[string]interface{}{
			"title":    req.Title,
			"priority": req.Priority,
		},
	})

	return &dto.TicketResponse{
		ID:              ticket.ID,
		TenantID:        ticket.TenantID,
		ConversationID:  ticket.ConversationID,
		Title:           ticket.Title,
		Description:     ticket.Description,
		Status:          ticket.Status,
		Priority:        ticket.Priority,
		AssignedAgentID: ticket.AssignedAgentID,
		CreatedAt:       ticket.CreatedAt,
		UpdatedAt:       ticket.UpdatedAt,
	}, nil
}

func (s *TicketService) GetAll(ctx context.Context, tenantID uint, page, limit int) ([]dto.TicketResponse, int64, error) {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 || limit > 100 {
		limit = 10
	}

	slog.InfoContext(ctx, "Fetching tickets",
		"tenant_id", tenantID,
		"page", page,
		"limit", limit,
	)

	tickets, total, err := s.ticketRepositoryInterface.FindAll(ctx, tenantID, page, limit)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to fetch tickets", "error", err)
		return nil, 0, fmt.Errorf("get all tickets: %w", err)
	}

	result := make([]dto.TicketResponse, 0, len(tickets))
	for _, row := range tickets {
		result = append(result, *row.ToTicketResponse())
	}

	slog.InfoContext(ctx, "Tickets fetched successfully",
		"tenant_id", tenantID,
		"total", total,
		"returned", len(result),
	)

	return result, total, nil
}

func (s *TicketService) UpdateStatus(
	ctx context.Context,
	tenantID, ticketID, userID uint,
	role, status string,
) error {
	if role != "admin" {
		slog.WarnContext(ctx, "Unauthorized ticket status update attempt",
			"user_id", userID,
			"role", role,
			"ticket_id", ticketID,
		)
		return ErrUnauthorized
	}

	slog.InfoContext(ctx, "Updating ticket status",
		"tenant_id", tenantID,
		"ticket_id", ticketID,
		"user_id", userID,
		"new_status", status,
	)

	ticket, err := s.ticketRepositoryInterface.FindByID(ctx, tenantID, ticketID)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to find ticket", "error", err)
		return fmt.Errorf("find ticket: %w", err)
	}
	if ticket == nil {
		slog.WarnContext(ctx, "Ticket not found", "ticket_id", ticketID)
		return ErrTicketNotFound
	}

	if err := s.ticketRepositoryInterface.UpdateStatus(ctx, tenantID, ticketID, status); err != nil {
		slog.ErrorContext(ctx, "Failed to update ticket status", "error", err)
		return fmt.Errorf("update status: %w", err)
	}

	slog.InfoContext(ctx, "Ticket status updated successfully",
		"ticket_id", ticketID,
		"new_status", status,
	)

	actorID := middleware.GetUserIDFromContext(ctx)
	actorRole := middleware.GetRoleFromContext(ctx)

	s.publisher.Publish(ctx, events.Event{
		TenantID:     tenantID,
		EventType:    events.TicketStatusChanged,
		ActorID:      &actorID,
		ActorRole:    actorRole,
		ResourceType: "ticket",
		ResourceID:   ticketID,
		Payload:      map[string]interface{}{"status": status},
	})

	return nil
}
