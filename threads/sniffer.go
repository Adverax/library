package threads

import (
	"context"
	"github.com/adverax/library/log"
)

type snifferWithLogging struct {
	logger log.Logger
}

func (that *snifferWithLogging) Enter(ctx context.Context, thread *Thread) {
	that.logger.Infof(ctx, "Thread enter %s", thread.identity.String())
}

func (that *snifferWithLogging) Leave(ctx context.Context, thread *Thread, err error) {
	if err != nil {
		that.logger.Errorf(ctx, "Leave thread %s with error: %s", thread.identity.String(), err.Error())
	} else {
		that.logger.Infof(ctx, "Leave thread %s", thread.identity.String())
	}
}

func NewSnifferWithLogging(logger log.Logger) Sniffer {
	return &snifferWithLogging{
		logger: logger,
	}
}

type dummySniffer struct{}

func (that *dummySniffer) Enter(ctx context.Context, thread *Thread) {
}

func (that *dummySniffer) Leave(ctx context.Context, thread *Thread, err error) {

}
