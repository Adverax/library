package events

import "context"

type Publisher interface {
	Publish(ctx context.Context, event *Event)
}

type dummyPublisher struct{}

func (that *dummyPublisher) Publish(ctx context.Context, event *Event) {
	// No-op
}

var DummyPublisher = &dummyPublisher{}
