package sync

import "context"

type Semaphore struct {
	pool chan struct{}
}

func NewSemaphore(size int) *Semaphore {
	s := &Semaphore{
		pool: make(chan struct{}, size),
	}
	for i := 0; i < size; i++ {
		s.pool <- struct{}{}
	}
	return s
}

func (s *Semaphore) Lock(ctx context.Context) error {
	select {
	case <-s.pool:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Semaphore) Unlock() {
	s.pool <- struct{}{}
}
