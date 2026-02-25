package events

import "context"

// SubscriberInterface mendefinisikan kontrak untuk semua event subscriber
type SubscriberInterface interface {
	Handle(ctx context.Context, event Event)
}
