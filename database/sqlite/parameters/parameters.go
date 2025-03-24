package parameters

import (
	"context"
	"errors"
	"fmt"
	"github.com/adverax/library/database/sqlite/query"
	"github.com/adverax/library/database/sqlite/sql"
	"github.com/adverax/library/exprs"
)

type Engine struct {
	db sql.Database
}

func (that *Engine) Initialize(ctx context.Context) (bool, error) {
	query := query.NewSelect().
		Select(query.FIELD("count(*)")).
		From(query.TABLE("sqlite_master")).
		Where(exprs.AND(
			exprs.EQ(query.FIELD("type"), exprs.VALUE("table")),
			exprs.EQ(query.FIELD("name"), exprs.VALUE("bootstrap")),
		))
	cnt, err := sql.ReadScalar[int64](ctx, that.db, query)
	if err != nil {
		return false, err
	}

	if cnt != 0 {
		return false, nil
	}

	db, err := that.db.DB()
	if err != nil {
		return false, fmt.Errorf("Scope: %w", err)
	}

	script := `
DROP TABLE IF EXISTS bootstrap;
CREATE TABLE bootstrap (key TEXT PRIMARY KEY, val TEXT);
CREATE UNIQUE INDEX bootstrap_key_idx ON bootstrap (key);`
	_, err = db.Exec(ctx, script)
	if err != nil {
		return false, err
	}

	return true, nil
}

func (that *Engine) GetParam(ctx context.Context, key string, defVal string) (string, error) {
	query := query.NewSelect().
		Select(query.FIELD("val")).
		From(query.TABLE("bootstrap")).
		Where(exprs.EQ(query.FIELD("key"), exprs.VALUE(key)))
	val, err := sql.ReadScalar[string](ctx, that.db, query)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return defVal, nil
		}
		return "", err
	}
	return val, nil
}

func (that *Engine) SetParam(ctx context.Context, key string, val string) error {
	db, err := that.db.DB()
	if err != nil {
		return fmt.Errorf("Scope: %w", err)
	}

	query := query.NewInsert("bootstrap").
		Columns("key", "val").
		Values(exprs.VALUE(key), exprs.VALUE(val)).
		OnConflict("UPDATE", []string{"key"}, query.NewSetter().Set("val", exprs.VALUE(val)))
	request := query.Build()
	_, err = db.Exec(ctx, request.Code(), request.Args()...)
	return err
}

func New(db sql.Database) *Engine {
	return &Engine{
		db: db,
	}
}
