package bus

import (
	"context"
	"github.com/adverax/library/events"
	"github.com/adverax/library/log"
	"sync"
)

type Event = events.Event

// Registrar is interface of registrar event handlers.
type Registrar interface {
	On(ctx context.Context, subject string, subscriber Subscriber)
	Off(ctx context.Context, subject string, subscriber Subscriber)
}

// Publisher is interface for publishing events
type Publisher interface {
	Publish(ctx context.Context, event Event)
}

type Control interface {
	Enter()
	Leave()
}

type Engine struct {
	sync.Mutex
	subscribers map[string]subscribers
	sniffer     Sniffer
	logger      log.Logger
	control     Control
}

func (that *Engine) Cleanup() {
	that.Lock()
	defer that.Unlock()

	that.subscribers = make(map[string]subscribers, 4)
}

func (that *Engine) On(
	ctx context.Context,
	subject string,
	action Subscriber,
) {
	that.Lock()
	defer that.Unlock()

	if actions, found := that.subscribers[subject]; found {
		that.subscribers[subject] = append(actions, action)
	} else {
		that.subscribers[subject] = subscribers{action}
	}

	that.sniffer.Asserted(ctx, subject, action)
}

func (that *Engine) Off(
	ctx context.Context,
	subject string,
	action Subscriber,
) {
	that.Lock()
	defer that.Unlock()

	if list, found := that.subscribers[subject]; found {
		index := list.indexOf(action)
		if index >= 0 {
			that.subscribers[subject] = append(list[:index], list[index+1:]...)
			that.sniffer.Retracted(ctx, subject, action)
		}
	}
}

func (that *Engine) Publish(
	ctx context.Context,
	event Event,
) {
	that.sniffer.Publish(ctx, event)

	that.Lock()
	defer that.Unlock()

	ss := that.subscribers[event.Subject]
	if ss == nil {
		return
	}

	for _, subscriber := range ss {
		that.control.Enter()
		go that.publish(ctx, subscriber, event)
	}
}

func (that *Engine) publish(ctx context.Context, subscriber Subscriber, event Event) {
	defer that.control.Leave()
	subscriber.HandleEvent(ctx, event)
}
