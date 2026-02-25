package events

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

type ActivityLog struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	TenantID     uint      `gorm:"not null;index" json:"tenant_id"`
	EventType    string    `gorm:"not null;index" json:"event_type"`
	ActorID      *uint     `gorm:"default:null;index" json:"actor_id"`
	ActorRole    string    `gorm:"default:null" json:"actor_role"`
	ResourceType string    `gorm:"default:null" json:"resource_type"`
	ResourceID   uint      `gorm:"default:null;index" json:"resource_id"`
	Data         JSON      `gorm:"type:json" json:"data"`
	CreatedAt    time.Time `gorm:"index" json:"created_at"`
}

type JSON map[string]interface{}

func (j JSON) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

func (j *JSON) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, j)
}
