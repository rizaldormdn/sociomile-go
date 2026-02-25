package events

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"gorm.io/gorm"
)

type ActivityLogger struct {
	db *gorm.DB
}

func NewActivityLogger(db *gorm.DB) *ActivityLogger {
	return &ActivityLogger{
		db: db,
	}
}

func (l *ActivityLogger) Handle(ctx context.Context, event Event) {
	payloadJSON, err := json.Marshal(event.Payload)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to marshal event payload",
			"event_type", event.EventType,
			"error", err,
		)
		return
	}

	var dataMap map[string]interface{}
	if err := json.Unmarshal(payloadJSON, &dataMap); err != nil {
		slog.ErrorContext(ctx, "Failed to unmarshal event payload",
			"event_type", event.EventType,
			"error", err,
		)
	}

	log := &ActivityLog{
		TenantID:     event.TenantID,
		EventType:    string(event.EventType),
		ActorID:      event.ActorID,
		ActorRole:    event.ActorRole,
		ResourceType: event.ResourceType,
		ResourceID:   event.ResourceID,
		Data:         dataMap,
		CreatedAt:    time.Now(),
	}

	if err := l.db.WithContext(ctx).Create(log).Error; err != nil {
		slog.ErrorContext(ctx, "Failed to save activity log",
			"event_type", event.EventType,
			"resource_id", event.ResourceID,
			"error", err,
		)
		return
	}

	slog.DebugContext(ctx, "Activity log saved",
		"event_type", event.EventType,
		"resource_id", event.ResourceID,
		"log_id", log.ID,
	)
}
