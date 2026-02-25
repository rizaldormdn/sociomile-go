package events

import (
	"context"
	"log/slog"
	"reflect"
	"sync"
)

type PublisherInterface interface {
	Publish(ctx context.Context, event Event)
	Subscribe(subsciber SubscriberInterface)
}

type Publisher struct {
	subscribers []SubscriberInterface
	mu          sync.RWMutex
}

func NewPublisher() *Publisher {
	return &Publisher{
		subscribers: make([]SubscriberInterface, 0),
	}
}

func (p *Publisher) Subscribe(subscriber SubscriberInterface) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.subscribers = append(p.subscribers, subscriber)
	slog.Info("Subscriber registered",
		"subsciber_type", getSubscriberType(subscriber),
	)
}

func (p *Publisher) Publish(ctx context.Context, event Event) {
	p.mu.RLock()
	subscribers := make([]SubscriberInterface, len(p.subscribers))
	copy(subscribers, p.subscribers)
	p.mu.RUnlock()

	if len(subscribers) == 0 {
		slog.DebugContext(ctx, "No subscribers for event",
			"event_type", event.EventType,
		)
		return
	}
	
	go func() {
		bgCtx := context.Background()

		for _, subscriber := range subscribers {
			go func(sub SubscriberInterface) {
				defer func() {
					if rec := recover(); rec != nil {
						slog.ErrorContext(ctx, "Subscriber panic recovered",
							"event_type", event.EventType,
							"subscriber_type", getSubscriberType(sub),
							"panic", rec,
						)
					}
				}()
				sub.Handle(bgCtx, event)
			}(subscriber)
		}
	}()
	slog.DebugContext(ctx, "Event published",
		"event_type", event.EventType,
		"subscriber_count", len(subscribers),
	)
}

func getSubscriberType(sub SubscriberInterface) string {
	if sub == nil {
		return "nil"
	}
	t := reflect.TypeOf(sub)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	return t.Name()
}
