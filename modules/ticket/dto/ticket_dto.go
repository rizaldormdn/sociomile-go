package dto

import (
	"time"
)

const (
	TicketStatusOpen       = "open"
	TicketStatusInProgress = "in_progress"
	TicketStatusResolved   = "resolved"
	TicketStatusClosed     = "closed"

	TicketPriorityLow    = "low"
	TicketPriorityMedium = "medium"
	TicketPriorityHigh   = "high"
)

type EscalateRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description" binding:"required"`
	Priority    string `json:"priority" binding:"required,oneof=low medium high"`
}

type UpdateTicketStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=open in_progress resolved closed"`
}

type TicketResponse struct {
	ID              uint      `json:"id"`
	TenantID        uint      `json:"tenantId"`
	ConversationID  uint      `json:"conversationId"`
	Title           string    `json:"title"`
	Description     string    `json:"description"`
	Status          string    `json:"status"`
	Priority        string    `json:"priority"`
	AssignedAgentID *uint     `json:"assignedAgentId"`
	AgentUsername   string    `json:"agentUsername"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

type TicketRow struct {
	ID              uint      `gorm:"column:id"`
	TenantID        uint      `gorm:"column:tenant_id"`
	ConversationID  uint      `gorm:"column:conversation_id"`
	Title           string    `gorm:"column:title"`
	Description     string    `gorm:"column:description"`
	Status          string    `gorm:"column:status"`
	Priority        string    `gorm:"column:priority"`
	AssignedAgentID *uint     `gorm:"column:assigned_agent_id"`
	CreatedAt       time.Time `gorm:"column:created_at"`
	UpdatedAt       time.Time `gorm:"column:updated_at"`
	AgentUsername   string    `gorm:"column:username"`
}

func (t *TicketRow) ToTicketResponse() *TicketResponse {
	return &TicketResponse{
		ID:              t.ID,
		TenantID:        t.TenantID,
		ConversationID:  t.ConversationID,
		Title:           t.Title,
		Description:     t.Description,
		Status:          t.Status,
		Priority:        t.Priority,
		AssignedAgentID: t.AssignedAgentID,
		AgentUsername:   t.AgentUsername,
		CreatedAt:       t.CreatedAt,
		UpdatedAt:       t.UpdatedAt,
	}
}
