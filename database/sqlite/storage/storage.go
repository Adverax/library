package storage

import (
	"context"
	"errors"
	"github.com/adverax/library/database/sqlite/query"
	"github.com/adverax/library/database/sqlite/sql"
	"github.com/adverax/library/exprs"
	"github.com/adverax/library/types/json"
)

type Engine struct {
}

func (that *Engine) Initialize(ctx context.Context, scope sql.Scope) (bool, error) {
	query := query.NewSelect().
		Select(query.FIELD("count(*)")).
		From(query.TABLE("sqlite_master")).
		Where(exprs.AND(
			exprs.EQ(query.FIELD("type"), exprs.VALUE("table")),
			exprs.EQ(query.FIELD("name"), exprs.VALUE("bootstrap")),
		))
	cnt, err := sql.ReadScalar[int64](ctx, scope, query)
	if err != nil {
		return false, err
	}

	if cnt != 0 {
		return false, nil
	}

	script := `
DROP TABLE IF EXISTS bootstrap;
CREATE TABLE bootstrap (key TEXT PRIMARY KEY, val TEXT);
CREATE UNIQUE INDEX bootstrap_key_idx ON bootstrap (key);`
	_, err = scope.Exec(ctx, script)
	if err != nil {
		return false, err
	}

	return true, nil
}

func (that *Engine) GetParam(ctx context.Context, scope sql.Scope, key string, defVal json.RawMessage) (json.RawMessage, error) {
	query := query.NewSelect().
		Select(query.FIELD("val")).
		From(query.TABLE("bootstrap")).
		Where(exprs.EQ(query.FIELD("key"), exprs.VALUE(key)))
	val, err := sql.ReadScalar[string](ctx, scope, query)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return defVal, nil
		}
		return nil, err
	}

	if json.IsEmpty([]byte(val)) {
		return defVal, nil
	}

	return []byte(val), nil
}

func (that *Engine) SetParam(ctx context.Context, scope sql.Scope, key string, val json.RawMessage) error {
	query := query.NewInsert("bootstrap").
		Columns("key", "val").
		Values(exprs.VALUE(key), exprs.VALUE(val)).
		OnConflict("UPDATE", []string{"key"}, query.NewSetter().Set("val", exprs.VALUE(string(val))))
	request := query.Build()
	_, err := scope.Exec(ctx, request.Code(), request.Args()...)
	return err
}

func New() *Engine {
	return &Engine{}
}
