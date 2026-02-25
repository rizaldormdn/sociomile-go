package events

import (
	"context"
	"log/slog"
)

type EventWorker struct {
	eventChan chan Event
}

func NewEventWorker(bufferSize int) *EventWorker {
	return &EventWorker{
		eventChan: make(chan Event, bufferSize),
	}
}

func (w *EventWorker) Start(ctx context.Context, handlers map[string]func(context.Context, Event)) {
	go func() {
		eventCounts := make(map[string]int)

		for {
			select {
			case <-ctx.Done():
				slog.Info("Event worker shutting down")
				return

			case event := <-w.eventChan:
				eventType := string(event.EventType)
				eventCounts[eventType]++
				slog.DebugContext(ctx, "Processing event",
					"event_type", eventType,
					"resource_id", event.ResourceID,
					"total_count", eventCounts[eventType],
				)

				if handler, ok := handlers[eventType]; ok {
					handler(ctx, event)
				}

				if eventCounts[eventType] > 100 {
					slog.WarnContext(ctx, "Event rate limit exceeded",
						"event_type", eventType,
						"count", eventCounts[eventType],
					)
				}
			}
		}
	}()
}

func (w *EventWorker) Publish(event Event) {
	select {
	case w.eventChan <- event:
	default:
		slog.Warn("Event queue full, dropping event",
			"event_type", event.EventType,
		)
	}
}
