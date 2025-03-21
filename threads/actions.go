package threads

import (
	"context"
	"github.com/adverax/library/events"
)

type Publisher interface {
	Publish(ctx context.Context, event events.Event)
}

func NewEventAction(
	publisher Publisher,
	key string,
	data interface{},
) Action {
	return ActionFunc(func(ctx context.Context) error {
		publisher.Publish(ctx, events.Event{Subject: key, Message: data})
		return nil
	})
}
