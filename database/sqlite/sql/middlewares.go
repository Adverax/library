package sql

import (
	"context"
	"fmt"
	"github.com/adverax/library/core"
	"github.com/adverax/library/log"
	"sync"
	"time"
)

const (
	EntitySQL = "SQL"
)

type Middleware func(handler Handler) Handler

func WithLogging(logger log.Logger) Middleware {
	return func(handler Handler) Handler {
		return NewCustomHandler(NewLoggingBehavior(logger), handler)
	}
}

func WithWarnings(logger log.Logger, limit core.Duration) Middleware {
	return func(handler Handler) Handler {
		return NewCustomHandler(NewWarningsBehavior(logger, limit), handler)
	}
}

func WithErrors(logger log.Logger) Middleware {
	return func(handler Handler) Handler {
		return NewCustomHandler(NewErrorsBehavior(logger), handler)
	}
}

func WithMetrics(metrics *Metrics) Middleware {
	return func(handler Handler) Handler {
		return NewCustomHandler(NewMetricsBehavior(metrics), handler)
	}
}

type DummyHandler struct{}

func (that *DummyHandler) Query(ctx context.Context, action QueryAction, query string, args ...interface{}) (Rows, error) {
	return action(ctx, query, args...)
}

func (that *DummyHandler) QueryRow(ctx context.Context, action QueryRowAction, query string, args ...interface{}) Row {
	return action(ctx, query, args...)
}

func (that *DummyHandler) Exec(ctx context.Context, action ExecAction, query string, args ...interface{}) (Result, error) {
	return action(ctx, query, args...)
}

func (that *DummyHandler) Prepare(ctx context.Context, action PrepareAction, query string) (Stmt, error) {
	return action(ctx, query)
}

func (that *DummyHandler) BeginTx(ctx context.Context, opts *TxOptions, action BeginAction) (Tx, error) {
	return action(ctx, opts)
}

func (that *DummyHandler) Rollback(ctx context.Context, action RollbackAction) error {
	return action(ctx)
}

func (that *DummyHandler) Commit(ctx context.Context, action CommitAction) error {
	return action(ctx)
}

func NewDummyHandler() *DummyHandler {
	return &DummyHandler{}
}

type CustomHandler struct {
	behavior Behavior
	next     Handler
}

func (that *CustomHandler) Query(ctx context.Context, action QueryAction, query string, args ...interface{}) (rows Rows, err error) {
	err = that.behavior.Apply(ctx, func(ctx context.Context) error {
		rows, err = that.next.Query(ctx, action, query, args...)
		return err
	}, query, args...)
	return
}

func (that *CustomHandler) QueryRow(ctx context.Context, action QueryRowAction, query string, args ...interface{}) (row Row) {
	_ = that.behavior.Apply(ctx, func(ctx context.Context) error {
		row = that.next.QueryRow(ctx, action, query, args...)
		return nil
	}, query, args...)
	return
}

func (that *CustomHandler) Exec(ctx context.Context, action ExecAction, query string, args ...interface{}) (res Result, err error) {
	err = that.behavior.Apply(ctx, func(ctx context.Context) error {
		res, err = that.next.Exec(ctx, action, query, args...)
		return err
	}, query, args...)
	return
}

func (that *CustomHandler) Prepare(ctx context.Context, action PrepareAction, query string) (res Stmt, err error) {
	err = that.behavior.Apply(ctx, func(ctx context.Context) error {
		res, err = that.next.Prepare(ctx, action, query)
		return err
	}, query)
	return
}

func (that *CustomHandler) BeginTx(ctx context.Context, opts *TxOptions, action BeginAction) (tx Tx, err error) {
	err = that.behavior.Apply(
		ctx,
		func(ctx context.Context) error {
			tx, err = that.next.BeginTx(ctx, opts, action)
			return err
		},
		"BEGIN TRANSACTION",
	)
	return
}

func (that *CustomHandler) Rollback(ctx context.Context, action RollbackAction) error {
	return that.behavior.Apply(
		ctx,
		func(ctx context.Context) error {
			return that.next.Rollback(ctx, action)
		},
		"ROLLBACK",
	)
}

func (that *CustomHandler) Commit(ctx context.Context, action CommitAction) error {
	return that.behavior.Apply(
		ctx,
		func(ctx context.Context) error {
			return that.next.Commit(ctx, action)
		},
		"COMMIT",
	)
}

func NewCustomHandler(behavior Behavior, next Handler) *CustomHandler {
	return &CustomHandler{
		behavior: behavior,
		next:     next,
	}
}

type Behavior interface {
	Apply(
		ctx context.Context,
		action func(ctx context.Context) error,
		query string,
		args ...interface{},
	) error
}

type DummyBehavior struct{}

func (that *DummyBehavior) Apply(
	ctx context.Context,
	action func(ctx context.Context) error,
	query string,
	args ...interface{},
) error {
	return action(ctx)
}

type LoggingBehavior struct {
	sync.Mutex
	logger log.Logger
}

func (that *LoggingBehavior) Apply(
	ctx context.Context,
	action func(ctx context.Context) error,
	query string,
	args ...interface{},
) error {

	logger := that.logger
	request := getQueryAsLiteral(query, args...)
	logger.WithFields(
		log.Fields{
			log.FieldKeyEntity: EntitySQL,
			log.FieldKeyAction: log.EntityActionOutcomeRequest,
			log.FieldKeyData:   request,
		},
	).Debug(ctx, "Request")

	started := time.Now()
	err := action(ctx)
	if err != nil {
		return err
	}
	duration := time.Now().Sub(started)

	logger.WithFields(
		log.Fields{
			log.FieldKeyDuration: duration,
			log.FieldKeyEntity:   EntitySQL,
			log.FieldKeyAction:   log.EntityActionIncomeResponse,
		},
	).Debug(ctx, "Response")

	return nil
}

func NewLoggingBehavior(logger log.Logger) *LoggingBehavior {
	return &LoggingBehavior{
		logger: logger,
	}
}

type WarningsBehavior struct {
	logger log.Logger
	limit  core.Duration
}

func (that *WarningsBehavior) Apply(
	ctx context.Context,
	action func(ctx context.Context) error,
	query string,
	args ...interface{},
) error {
	started := time.Now()
	err := action(ctx)
	if err != nil {
		return err
	}

	duration := time.Now().Sub(started)

	limit, err := that.limit.Get(ctx)
	if err != nil {
		return err
	}

	if duration > limit {
		that.logger.WithFields(
			log.Fields{
				"duration": duration,
				"type":     "sql",
				"cause":    "slow",
			},
		).Warningf(ctx, "SQL > %s", getQueryAsLiteral(query, args...))
	}

	return err
}

func NewWarningsBehavior(logger log.Logger, limit core.Duration) *WarningsBehavior {
	return &WarningsBehavior{
		logger: logger,
		limit:  limit,
	}
}

type ErrorsBehavior struct {
	logger log.Logger
}

func (that *ErrorsBehavior) Apply(
	ctx context.Context,
	action func(ctx context.Context) error,
	query string,
	args ...interface{},
) error {
	err := action(ctx)
	if err != nil {
		that.logger.
			WithError(err).
			WithField("type", "sql").
			Warningf(ctx, "SQL: %s", getQueryAsLiteral(query, args...))
	}

	return err
}

func NewErrorsBehavior(logger log.Logger) *ErrorsBehavior {
	return &ErrorsBehavior{
		logger: logger,
	}
}

type accumulator interface {
	Add(duration time.Duration)
}

type Metrics struct {
	Success  accumulator
	Warnings accumulator
	Errors   accumulator
}

type MetricsBehavior struct {
	metrics *Metrics
}

func (that *MetricsBehavior) Apply(
	ctx context.Context,
	action func(ctx context.Context) error,
	query string,
	args ...interface{},
) error {
	started := time.Now()
	err := action(ctx)
	if err != nil {
		that.metrics.Errors.Add(0)
		return err
	}
	duration := time.Now().Sub(started)
	that.metrics.Success.Add(duration)
	return nil
}

func NewMetricsBehavior(metrics *Metrics) *MetricsBehavior {
	if metrics.Success == nil {
		metrics.Success = &Metric{}
	}
	if metrics.Warnings == nil {
		metrics.Warnings = &Metric{}
	}
	if metrics.Errors == nil {
		metrics.Errors = &Metric{}
	}
	return &MetricsBehavior{
		metrics: metrics,
	}
}

func getQueryAsLiteral(query string, args ...interface{}) string {
	//query = strings.ReplaceAll(query, "\n", " ")
	//return fmt.Sprintf("%s <== %v", strings.TrimSpace(query), args)
	return fmt.Sprintf("%s <== %v", query, args)
}
