package sync

import "sync"

type Latch struct {
	mx      sync.Mutex
	locker  Locker
	counter int
}

func (that *Latch) Lock() {
	that.mx.Lock()
	defer that.mx.Unlock()

	if that.counter == 0 {
		that.locker.Lock()
	}
	that.counter++
}

func (that *Latch) Unlock() {
	that.mx.Lock()
	defer that.mx.Unlock()

	if that.counter > 0 {
		that.counter--
		if that.counter == 0 {
			that.locker.Unlock()
		}
	}
}

func (that *Latch) IsLocked() bool {
	return that.counter > 0
}

func NewLatch(locker Locker, count int) *Latch {
	return &Latch{
		locker:  locker,
		counter: count,
	}
}
