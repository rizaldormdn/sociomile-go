package websocket

import (
	"context"
	"log/slog"
	"sociomile/pkg/events"
)

type WebSocketSubscriber struct {
	hub *Hub
}

func NewWebSocketSubscriber(hub *Hub) *WebSocketSubscriber {
	return &WebSocketSubscriber{hub: hub}
}

func (s *WebSocketSubscriber) Handle(ctx context.Context, event events.Event) {
	message := s.createMessage(event)

	slog.DebugContext(ctx, "Broadcasting event via WebSocket",
		"event_type", event.EventType,
		"resource_type", event.ResourceType,
		"resource_id", event.ResourceID,
		"tenant_id", event.TenantID,
	)

	s.routeMessage(event, message)
}

func (s *WebSocketSubscriber) createMessage(event events.Event) map[string]interface{} {
	return map[string]interface{}{
		"type":          "event",
		"event_type":    event.EventType,
		"resource_type": event.ResourceType,
		"resource_id":   event.ResourceID,
		"tenant_id":     event.TenantID,
		"payload":       event.Payload,
		"actor_role":    event.ActorRole,
	}
}

func (s *WebSocketSubscriber) routeMessage(event events.Event, message map[string]interface{}) {
	switch event.EventType {

	case events.WebhookReceived:
		slog.Info("WebhookReceived routing",
			"resource_id", event.ResourceID,
			"tenant_id", event.TenantID,
			"room_clients", len(s.hub.rooms[event.ResourceID]),
		)
		s.hub.SendToRoom(event.ResourceID, message)
		s.hub.SendToRoleInTenant(event.TenantID, "admin", message)

	case events.ConversationCreated:
		s.hub.SendToRoleInTenant(event.TenantID, "admin", message)

	case events.ConversationAssigned:
		if agentID, ok := toUint(event.Payload["agent_id"]); ok {
			s.hub.SendToUser(agentID, message)
		}
		s.hub.SendToRoleInTenant(event.TenantID, "admin", message)

	case events.ConversationReplied:
		s.hub.SendToRoom(event.ResourceID, message)
		s.hub.SendToRoleInTenant(event.TenantID, "admin", message)

	case events.ConversationStatusChanged:
		s.hub.SendToRoom(event.ResourceID, message)
		s.hub.SendToRoleInTenant(event.TenantID, "admin", message)

	case events.TicketCreated, events.TicketStatusChanged:
		s.hub.SendToRoleInTenant(event.TenantID, "admin", message)

	case events.UserLoggedIn:
		break

	default:
		s.hub.SendToTenant(event.TenantID, message)
	}
}

func toUint(v interface{}) (uint, bool) {
	switch val := v.(type) {
	case float64:
		return uint(val), true
	case int:
		return uint(val), true
	case int64:
		return uint(val), true
	case uint:
		return val, true
	case uint64:
		return uint(val), true
	}
	return 0, false
}
