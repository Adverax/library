package sync

type Locker interface {
	Lock()
	Unlock()
}

type RWLocker interface {
	Locker
	RLock()
	RUnlock()
}
