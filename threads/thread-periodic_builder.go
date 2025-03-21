package threads

import (
	"fmt"
	"github.com/adverax/library/policy"
)

type PeriodicThreadBuilder struct {
	thread *Thread
}

func NewPeriodicThreadBuilder() *PeriodicThreadBuilder {
	return &PeriodicThreadBuilder{
		thread: newThread(),
	}
}

func (that *PeriodicThreadBuilder) Identity(class, name string) *PeriodicThreadBuilder {
	that.thread.identity = Identity{Class: class, Name: name}
	return that
}

func (that *PeriodicThreadBuilder) Action(action Action) *PeriodicThreadBuilder {
	that.thread.task.action = action
	return that
}

func (that *PeriodicThreadBuilder) Wakeup(wakeup Trigger) *PeriodicThreadBuilder {
	that.thread.task.wakeup = wakeup
	return that
}

func (that *PeriodicThreadBuilder) Policy(policy policy.Policy) *PeriodicThreadBuilder {
	that.thread.task.policy = policy
	return that
}

func (that *PeriodicThreadBuilder) ErrorHandler(handler ErrorHandler) *PeriodicThreadBuilder {
	that.thread.task.handler = handler
	return that
}

func (that *PeriodicThreadBuilder) Build() (*Thread, error) {
	if err := that.checkRequiredParams(); err != nil {
		return nil, fmt.Errorf("Build: %w", err)
	}

	return that.thread, nil
}

func (that *PeriodicThreadBuilder) checkRequiredParams() error {
	if that.thread.task.action == nil {
		return ErrRequiredFieldAction
	}

	if that.thread.identity.Name == "" {
		return ErrRequiredFieldName
	}

	if that.thread.task.timer == nil {
		return ErrRequiredFieldTimer
	}

	return nil
}
