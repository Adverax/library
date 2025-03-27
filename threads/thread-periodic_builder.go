package threads

import (
	"github.com/adverax/library/core"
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

func (that *PeriodicThreadBuilder) WithIdentity(class, name string) *PeriodicThreadBuilder {
	that.thread.identity = Identity{Class: class, Name: name}
	return that
}

func (that *PeriodicThreadBuilder) WithAction(action Action) *PeriodicThreadBuilder {
	that.thread.task.action = action
	return that
}

func (that *PeriodicThreadBuilder) WithWakeup(wakeup Trigger) *PeriodicThreadBuilder {
	that.thread.task.wakeup = wakeup
	return that
}

func (that *PeriodicThreadBuilder) WithPolicy(policy policy.Policy) *PeriodicThreadBuilder {
	that.thread.policy = policy
	return that
}

func (that *PeriodicThreadBuilder) WithErrorHandler(errors ErrorHandler) *PeriodicThreadBuilder {
	that.thread.errors = errors
	return that
}

func (that *PeriodicThreadBuilder) Build() (*Thread, error) {
	if err := that.checkRequiredParams(); err != nil {
		return nil, core.WrapError("Build", err)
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
