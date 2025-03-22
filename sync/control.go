package sync

import (
	"context"
	"sync"
)

type WaitGroup struct {
	wg sync.WaitGroup
}

func (that *WaitGroup) Enter() {
	that.wg.Add(1)
}

func (that *WaitGroup) Leave() {
	that.wg.Done()
}

func (that *WaitGroup) Wait() {
	that.wg.Wait()
}

func (that *WaitGroup) WaitWithContext(ctx context.Context) error {
	done := make(chan struct{}, 1)

	go func() {
		that.wg.Wait()
		done <- struct{}{}
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func NewWaitGroup() *WaitGroup {
	return &WaitGroup{}
}

type DummyWaitGroup struct {
}

func (that *DummyWaitGroup) Enter() {
}

func (that *DummyWaitGroup) Leave() {
}

func (that *DummyWaitGroup) Wait() {
}

func (that *DummyWaitGroup) WaitWithContext(ctx context.Context) error {
	return nil
}

var dummyWaitGroup = new(DummyWaitGroup)

func NewDummyWaitGroup() *DummyWaitGroup {
	return dummyWaitGroup
}
