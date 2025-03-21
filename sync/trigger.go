package sync

import "sync"

type Trigger struct {
	sync.Mutex
	ch     chan struct{}
	closed bool
}

func (t *Trigger) Channel() <-chan struct{} {
	t.Lock()
	defer t.Unlock()

	return t.ch
}

func (t *Trigger) Enable() {
	t.Lock()
	defer t.Unlock()

	if !t.closed {
		close(t.ch)
		t.closed = true
	}
}

func (t *Trigger) Disable() {
	t.Lock()
	defer t.Unlock()

	if t.closed {
		t.closed = false
		t.ch = make(chan struct{}, 1)
	}
}

func NewTrigger(enabled bool) *Trigger {
	t := &Trigger{
		ch:     make(chan struct{}, 1),
		closed: false,
	}
	if enabled {
		t.Enable()
	}
	return t
}
