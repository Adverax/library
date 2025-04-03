package sql

import (
	"context"
	"errors"
	"github.com/adverax/library/core"
)

type SelectRequest interface {
	Read(ctx context.Context, source Source, reader func(Scanner) error) error
	ReadRow(ctx context.Context, source Source, reader func(Row) error) error
}

type dummyErrorBuilder struct{}

func (that *dummyErrorBuilder) Build(ctx context.Context, err error, msg string) error {
	if err == nil {
		return nil
	}
	return core.WrapError(msg, err)
}

// FromContext - Extract scope from context
func FromContext(ctx context.Context, key DbId) Scope {
	val := ctx.Value(key)
	if c, valid := val.(Scope); valid {
		return c
	}
	return nil
}

// ToContext - Append scope into context
func ToContext(
	ctx context.Context,
	scope Scope,
) context.Context {
	return context.WithValue(ctx, scope.DbId(ctx), scope)
}

// Read - reads data from database with context
func Read(
	ctx context.Context,
	source Source,
	reader func(scanner Scanner) error,
	query string,
	args ...interface{},
) error {
	scope := source.Scope(ctx)

	rs, err := scope.Query(ctx, query, args...)
	if err != nil {
		return core.WrapError("ExecContext", err)
	}
	defer rs.Close()

	for rs.Next() {
		err := reader(rs)
		if err != nil {
			return core.WrapError("reader", err)
		}
	}

	if err := rs.Err(); err != nil {
		if errors.Is(err, ErrNoRows) {
			return core.WrapError("Err", err)
		}
	}

	return nil
}

// ReadRow - reads single row from database with context
func ReadRow(
	ctx context.Context,
	source Source,
	reader func(row Row) error,
	query string,
	args ...interface{},
) error {
	scope := source.Scope(ctx)
	r := scope.QueryRow(ctx, query, args...)
	if err := reader(r); err != nil {
		return core.WrapError("reader", err)
	}

	return nil
}

// ReadScalar - returns scalar from database
func ReadScalar[T any](
	ctx context.Context,
	source Source,
	query SelectRequest,
) (res T, err error) {
	err = query.ReadRow(ctx, source, func(scanner Row) error {
		return scanner.Scan(&res)
	})
	return
}

// ReadSlice - returns slice from database
func ReadSlice[T any](
	ctx context.Context,
	source Source,
	query SelectRequest,
) (res []T, err error) {
	res = make([]T, 0, 256)
	err = query.Read(ctx, source, func(scanner Scanner) error {
		var id T
		err := scanner.Scan(&id)
		if err != nil {
			return core.WrapError("Scan", err)
		}
		res = append(res, id)
		return nil
	})

	return
}

// ReadMap - returns map from database
func ReadMap[T comparable, V any](
	ctx context.Context,
	source Source,
	query SelectRequest,
) (res map[T]V, err error) {
	res = make(map[T]V, 256)

	err = query.Read(ctx, source, func(scanner Scanner) error {
		var id T
		var val V
		err := scanner.Scan(&id, &val)
		if err != nil {
			return core.WrapError("Scan", err)
		}
		res[id] = val
		return nil
	})

	return
}
