package threads

import (
	"context"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"testing"
	"time"
)

type ThreadBuilderShould struct {
	suite.Suite
}

func TestThreadBuilder(t *testing.T) {
	t.Parallel()
	suite.Run(t, new(ThreadBuilderShould))
}

func (s *ThreadBuilderShould) TestBuild_RequiredParams_ReturnThread() {
	const class = "class"
	const name = "name"
	action := ActionFunc(func(ctx context.Context) error { return nil })
	thread, err := NewThreadBuilder().
		WithIdentity(class, name).
		WithAction(action).
		WithTimer(NewIntervalTimer(10 * time.Millisecond)).
		Build()
	assert.NoError(s.T(), err)
	assert.NotNil(s.T(), thread)

	assert.Equal(s.T(), class, thread.identity.Class)
	assert.Equal(s.T(), name, thread.identity.Name)
}

func (s *ThreadBuilderShould) TestBuild_Execute_BriefMethod() {
	var called bool
	action := ActionFunc(func(ctx context.Context) error {
		called = true
		return nil
	})
	ctx := context.Background()
	mngr, err := NewBuilder().Build()
	require.NoError(s.T(), err)
	thread, err := NewThreadBuilder().
		WithIdentity("class", "name").
		WithAction(action).
		WithTimer(NewIntervalTimer(10 * time.Millisecond)).
		Build()
	assert.NoError(s.T(), err)
	assert.NotNil(s.T(), thread)
	mngr.Start(ctx, thread)
	time.Sleep(100 * time.Millisecond)
	assert.True(s.T(), called)
	mngr.Close()
}

func (s *ThreadBuilderShould) TestBuild_Execute_LongMethod() {
	var called bool
	action := ActionFunc(func(ctx context.Context) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Hour):
			break
		}

		called = true
		return nil
	})
	ctx := context.Background()
	mngr, err := NewBuilder().Build()
	require.NoError(s.T(), err)
	thread, err := NewThreadBuilder().
		WithIdentity("class", "name").
		WithAction(action).
		WithTimer(NewIntervalTimer(10 * time.Millisecond)).
		Build()
	assert.NoError(s.T(), err)
	assert.NotNil(s.T(), thread)
	mngr.Start(ctx, thread)
	time.Sleep(100 * time.Millisecond)
	mngr.Close()
	assert.False(s.T(), called)
}
