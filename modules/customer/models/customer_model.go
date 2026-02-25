package models

import "time"

type Customer struct {
	ID         uint      `gorm:"primaryKey;autoIncrement"`
	TenantID   uint      `gorm:"not null"`
	ExternalID string    `gorm:"size:255; not null"`
	Name       *string   `gorm:"column:name"`
	Channel    string    `gorm:"column:channel;not null"`
	CreatedAt  time.Time `gorm:"column:created_at"`
	UpdatedAt  time.Time `gorm:"column:updated_at"`
}
