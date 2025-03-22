package sync

import "context"

type Locker interface {
	Lock()
	Unlock()
}

type RWLocker interface {
	Locker
	RLock()
	RUnlock()
}

type Waiter interface {
	Wait()
	WaitWithContext(ctx context.Context) error
}

type Control interface {
	Enter()
	Leave()
}
