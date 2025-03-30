package events

import "context"

type Notifier interface {
	Notify(ctx context.Context, event *Event) error
}

type NotifierEx interface {
	NotifyEx(ctx context.Context, event *EventEx) error
}

type Publisher interface {
	Publish(ctx context.Context, event *Event)
}

type PublisherEx interface {
	PublishEx(ctx context.Context, event *EventEx)
}

type dummyNotifier struct{}

func (that *dummyNotifier) Notify(ctx context.Context, event *Event) error {
	// No-op
	return nil
}

func (that *dummyNotifier) NotifyEx(ctx context.Context, event *EventEx) error {
	// No-op
	return nil
}

type dummyPublisher struct{}

func (that *dummyPublisher) Publish(ctx context.Context, event *Event) {
	// No-op
}

func (that *dummyPublisher) PublishEx(ctx context.Context, event *EventEx) {
	// No-op
}

var (
	DummyNotifier  = &dummyNotifier{}
	DummyPublisher = &dummyPublisher{}
)
