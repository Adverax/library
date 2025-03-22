package sync

import (
	"context"
	"sync"
)

type CancelerStatus int

const (
	CancelerStatusNone CancelerStatus = iota
	CancelerStatusRestart
	CancelerStatusHalt
)

type CancelerState struct {
	Status CancelerStatus
	Cause  string
}

type Canceler struct {
	sync.Mutex
	cancel context.CancelFunc
	state  *CancelerState
}

func (that *Canceler) Cancel(state *CancelerState) {
	that.Lock()
	defer that.Unlock()

	if that.state != nil {
		return
	}

	that.state = state
	that.cancel()
}

func (that *Canceler) State() *CancelerState {
	that.Lock()
	defer that.Unlock()

	return that.state
}

func NewCanceler(
	cancel context.CancelFunc,
) *Canceler {
	return &Canceler{
		cancel: cancel,
	}
}
