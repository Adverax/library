package web

import (
	"context"
	"net/http"
	"time"

	"github.com/adverax/library/core"
	"github.com/adverax/library/policy"
)

type HttpMetrics interface {
	IncRequests()
	IncDuration(time.Duration)
	IncFailures()
	IncErrors()
	IncRx(int64)
	IncTx(int64)
}

type PolicyWithMetrics struct {
	Policy  policy.Policy
	metrics HttpMetrics
}

func (that *PolicyWithMetrics) Execute(ctx context.Context, action policy.Action) error {
	delivery := HttpDeliveryFromContext(ctx)
	if delivery == nil {
		return that.Policy.Execute(ctx, action)
	}

	started := time.Now()
	that.before(delivery.Request)
	err := that.Policy.Execute(ctx, action)
	that.after(delivery.Request, delivery.Response, err, started)

	return err
}

func (that *PolicyWithMetrics) before(request *http.Request) {
	that.metrics.IncRequests()
}

func (that *PolicyWithMetrics) after(request *http.Request, resp *http.Response, err error, started time.Time) {
	finished := time.Now()
	that.metrics.IncDuration(finished.Sub(started))

	if err != nil {
		e := core.Cause(err)
		if _, ok := e.(*HttpError); ok {
			that.metrics.IncFailures()
		} else {
			that.metrics.IncErrors()
		}
	}

	if resp != nil {
		that.metrics.IncRx(resp.ContentLength)
	}
	that.metrics.IncTx(request.ContentLength)
}

func NewPolicyWithMetrics(
	policy policy.Policy,
	metrics HttpMetrics,
) *PolicyWithMetrics {
	return &PolicyWithMetrics{
		Policy:  policy,
		metrics: metrics,
	}
}
