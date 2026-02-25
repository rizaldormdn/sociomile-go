package models

import (
	customerModels "sociomile/modules/customer/models"
	"time"
)

type Conversation struct {
	ID              uint                    `gorm:"primaryKey;autoIncrement" json:"id"`
	TenantID        uint                    `gorm:"column:tenant_id;not null" json:"tenant_id"`
	CustomerID      uint                    `gorm:"column:customer_id;not null" json:"customer_id"`
	Status          string                  `gorm:"type:enum('open', 'assigned', 'closed')" json:"status"`
	AssignedAgentID *uint                   `gorm:"column:assigned_agent_id" json:"assigned_agent_id"`
	UnreadCount     int                     `gorm:"column:unread_count"`
	LastMessageAt   time.Time               `gorm:"default:null;index"`
	CreatedAt       time.Time               `gorm:"column:created_at" json:"created_at"`
	UpdatedAt       time.Time               `gorm:"column:updated_at" json:"updated_at"`
	Customer        customerModels.Customer `gorm:"foreignKey:CustomerID"`
}

type Message struct {
	ID             uint   `gorm:"primaryKey;autoIncrement"`
	ConversationID uint   `gorm:"not null"`
	SenderID       *uint  `gorm:"default:null"`
	SenderType     string `gorm:"type:enum('customer','agent');not null"`
	Message        string `gorm:"type:text;not null"`
	MessageType    string `gorm:"column:message_type;not null"`
	IsRead         bool   `gorm:"column:is_read;default:0"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
