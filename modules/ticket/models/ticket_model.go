package models

import "time"

type Ticket struct {
	ID              uint      `gorm:"primaryKey;autoIncrement"`
	TenantID        uint      `gorm:"column:tenant_id;not null"`
	ConversationID  uint      `gorm:"column:conversation_id;not null;unique"`
	Title           string    `gorm:"column:title;not null"`
	Description     string    `gorm:"column:description"`
	Status          string    `gorm:"column:status;type:enum('open','in_progress','resolved','closed');default:'open'"`
	Priority        string    `gorm:"column:priority;type:enum('low','medium','high');default:'medium'"`
	AssignedAgentID *uint     `gorm:"column:assigned_agent_id;default:null"`
	CreatedAt       time.Time `gorm:"column:created_at"`
	UpdatedAt       time.Time `gorm:"column:updated_at"`
}
