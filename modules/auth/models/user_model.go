package models

import (
	tenantModel "sociomile/modules/tenant/models"
	"time"
)

type User struct {
	ID         uint   `gorm:"primaryKey"`
	TenantID   uint   `gorm:"not null;index"`
	Username   string `gorm:"not null"`
	Email      string `gorm:"unique;not null"`
	Password   string `gorm:"not null"`
	Role       string `gorm:"type:enum('admin','agent');not null"`
	Status     string `gorm:"type:enum('active','inactive');not null; default:active"`
	LastSeenAt *time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
	Tenant     tenantModel.Tenant `gorm:"foreignKey:TenantID"`
}

type RefreshToken struct {
	ID        uint      `gorm:"primaryKey"`
	UserID    uint      `gorm:"not null;index"`
	TenantID  uint      `gorm:"not null;index"`
	Token     string    `gorm:"unique;not null"`
	ExpiresAt time.Time `gorm:"not null"`
	CreatedAt time.Time
}
