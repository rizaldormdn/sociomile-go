package dto

import (
	"time"
)

const (
	StatusOpen     = "open"
	StatusAssigned = "assigned"
	StatusClosed   = "closed"

	SenderCustomer = "customer"
	SenderAgent    = "agent"
)

type ConversationListRequest struct {
	Status          string `form:"status" binding:"omitempty,oneof=open assigned closed"`
	AssignedAgentID uint   `form:"assigned_agent"`
	Page            int    `form:"page" binding:"min=1"`
	Limit           int    `form:"limit" binding:"min=1,max=100"`
}

type AgentReplyRequest struct {
	Message string `json:"message" binding:"required,max=5000"`
}

type AssignAgentRequest struct {
	AgentID uint `json:"agentId" binding:"required,gt=0"`
}

type ConversationUpdateRequest struct {
	Status *string `json:"status" binding:"required,oneof=open assigned closed"`
}

type LastMessageResponse struct {
	Message     string `json:"message"`
	SenderType  string `json:"senderType"`
	Channel     string `json:"channel"`
	UnreadCount int    `json:"unreadCount"`
	CreatedAt   string `json:"createdAt"`
}

type MessageResponse struct {
	ID             uint   `json:"id"`
	ConversationID uint   `json:"conversationId"`
	SenderType     string `json:"senderType"`
	Message        string `json:"message"`
	CreatedAt      string `json:"createdAt"`
}

type ConversationListItem struct {
	ID               uint                 `json:"id"`
	CustomerID       uint                 `json:"customerId"`
	Status           string               `json:"status"`
	AssignedAgentID  *uint                `json:"assignedAgentId"`
	AgentName        string               `json:"agentName"`
	CreatedAt        string               `json:"createdAt"`
	UpdatedAt        string               `json:"updatedAt"`
	CustomerName     *string              `json:"customerName"`
	Channel          *string              `json:"channel"`
	UnreadCount      int                  `json:"unreadCount"`
	EscalateToTicket bool                 `json:"escalateToTicket"`
	TicketStatus     string               `json:"ticketStatus"`
	TicketPriority   string               `json:"ticketPriority"`
	LastMessage      *LastMessageResponse `json:"lastMessage,omitempty"`
}

type ConversationDetail struct {
	ID               uint      `json:"id"`
	CustomerID       uint      `json:"customerId"`
	Status           string    `json:"status"`
	AssignedAgentID  *uint     `json:"assignedAgentId"`
	CreatedAt        time.Time `json:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt"`
	CustomerName     *string   `json:"customerName"`
	Channel          *string   `json:"channel"`
	EscalateToTicket bool      `json:"escalateToTicket"`
	TicketStatus     string    `json:"ticketStatus"`
	TicketPriority   string    `json:"ticketPriority"`
	AgentUsername    string    `json:"agentUsername"`
}

type ConversationDetailMessage struct {
	ConversationDetail
	Messages []MessageResponse `json:"messages"`
}

type ConversationListResponse struct {
	Items []ConversationListItem `json:"items"`
	Total int64                  `json:"total"`
	Page  int                    `json:"page"`
	Limit int                    `json:"limit"`
}

type ConversationRow struct {
	ID                    uint      `gorm:"column:id"`
	TenantID              uint      `gorm:"column:tenant_id"`
	CustomerID            uint      `gorm:"column:customer_id"`
	EscalateToTicket      int       `gorm:"column:escalate_to_ticket"`
	TicketStatus          string    `gorm:"column:ticket_status"`
	TicketPriority        string    `gorm:"column:ticket_priority"`
	Status                string    `gorm:"column:status"`
	AssignedAgentID       *uint     `gorm:"column:assigned_agent_id"`
	AgentName             string    `gorm:"column:agent_name"`
	CreatedAt             time.Time `gorm:"column:created_at"`
	UpdatedAt             time.Time `gorm:"column:updated_at"`
	CustomerName          *string   `gorm:"column:name"`
	Channel               *string   `gorm:"column:channel"`
	LastMessage           *string   `gorm:"column:last_message"`
	LastMessageSenderType *string   `gorm:"column:last_message_sender_type"`
	LastMessageCreatedAt  *string   `gorm:"column:last_message_created_at"`
	UnreadCount           int       `gorm:"column:unread_count"`
}

func (r *ConversationRow) ToListItem() ConversationListItem {
	item := ConversationListItem{
		ID:               r.ID,
		CustomerID:       r.CustomerID,
		EscalateToTicket: r.EscalateToTicket > 0,
		TicketStatus:     r.TicketStatus,
		TicketPriority:   r.TicketPriority,
		Status:           r.Status,
		AssignedAgentID:  r.AssignedAgentID,
		AgentName:        r.AgentName,
		CreatedAt:        r.CreatedAt.Format(time.RFC3339),
		UpdatedAt:        r.UpdatedAt.Format(time.RFC3339),
		CustomerName:     r.CustomerName,
		Channel:          r.Channel,
		UnreadCount:      r.UnreadCount,
	}

	if r.LastMessage != nil && r.LastMessageSenderType != nil && r.LastMessageCreatedAt != nil {
		channel := ""
		if r.Channel != nil {
			channel = *r.Channel
		}
		item.LastMessage = &LastMessageResponse{
			Message:     *r.LastMessage,
			SenderType:  *r.LastMessageSenderType,
			Channel:     channel,
			UnreadCount: r.UnreadCount,
			CreatedAt:   *r.LastMessageCreatedAt,
		}
	}

	return item
}
