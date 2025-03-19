package core

import (
	"context"
)

type nonCancelableContext struct {
	context.Context
}

func NewNonCancelableContext(ctx context.Context) context.Context {
	return &nonCancelableContext{Context: ctx}
}

func (that *nonCancelableContext) Done() <-chan struct{} {
	return dummyDone
}

var dummyDone = make(chan struct{})
