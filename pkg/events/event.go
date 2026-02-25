package events

type EventType string

const (
	// Auth Events
	UserRegistered EventType = "user.registered"
	UserLoggedIn   EventType = "user.logged_in"

	// Conversation Events
	ConversationCreated       EventType = "conversation.created"
	ConversationAssigned      EventType = "conversation.assigned"
	ConversationReplied       EventType = "conversation.replied"
	ConversationStatusChanged EventType = "conversation.status_changed"
	ConversationEscalated     EventType = "conversation.escalated"

	// Ticket Events
	TicketCreated       EventType = "ticket.created"
	TicketStatusChanged EventType = "ticket.status_changed"

	// Channel Events
	WebhookReceived EventType = "webhook.received"

	// Tenant Events
	TenantCreated EventType = "tenant.created"
)

type Event struct {
	TenantID     uint                   `json:"tenant_id"`
	EventType    EventType              `json:"event_type"`
	ActorID      *uint                  `json:"actor_id,omitempty"`
	ActorRole    string                 `json:"actor_role"`
	ResourceType string                 `json:"resource_type"`
	ResourceID   uint                   `json:"resource_id"`
	Payload      map[string]interface{} `json:"payload"`
	CreatedAt    interface{}            `json:"created_at,omitempty"`
}
