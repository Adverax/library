package migrations

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/adverax/library/core"
	"github.com/adverax/library/database/sqlite/sql"
	"github.com/adverax/library/exprs"
	"sort"
)

const paramMigration = "migration"

type MigrationAction func(ctx context.Context, scope sql.Scope) error

type Parameters interface {
	Initialize(ctx context.Context, scope sql.Scope) (bool, error)
	GetParam(ctx context.Context, scope sql.Scope, key string, defVal json.RawMessage) (json.RawMessage, error)
	SetParam(ctx context.Context, scope sql.Scope, key string, val json.RawMessage) error
}

type Collector interface {
	AddAction(sequence string, action MigrationAction)
	AddScript(sequence string, expression exprs.Expression)
}

type migration struct {
	sequence string
	action   MigrationAction
}

type migrations []*migration

func (that migrations) Len() int {
	return len(that)
}

func (that migrations) Less(i, j int) bool {
	return that[i].sequence < that[j].sequence
}

func (that migrations) Swap(i, j int) {
	that[i], that[j] = that[j], that[i]
}

type MigrationDefiner interface {
	DefineMigrations(ctx context.Context, migrator Collector) error
}

type MigrationDefinerFunc func(ctx context.Context, migrator Collector) error

func (fn MigrationDefinerFunc) Define(ctx context.Context, migrator Collector) error {
	return fn(ctx, migrator)
}

type Engine struct {
	migrations map[string]*migration
	parameters Parameters
}

func (that *Engine) Clear() {
	that.migrations = nil
}

func (that *Engine) AddAction(sequence string, action MigrationAction) {
	that.append(sequence, action)
}

func (that *Engine) AddScript(sequence string, script exprs.Expression) {
	that.append(sequence, makeScriptAction(script))
}

func (that *Engine) append(sequence string, action MigrationAction) {
	if that.migrations == nil {
		that.migrations = make(map[string]*migration)
	}
	if _, ok := that.migrations[sequence]; ok {
		panic(fmt.Sprintf("migration %s already defined", sequence))
	}
	that.migrations[sequence] = &migration{
		sequence: sequence,
		action:   action,
	}
}

func (that *Engine) Define(ctx context.Context, definers ...MigrationDefiner) error {
	for _, definer := range definers {
		err := definer.DefineMigrations(ctx, that)
		if err != nil {
			return err
		}
	}
	return nil
}

func (that *Engine) Apply(ctx context.Context, db sql.DB) error {
	migrated, err := that.getMigrationPoint(ctx, db)
	if err != nil {
		return core.WrapError("getMigrationPoint", err)
	}

	return that.execute(ctx, db, migrated)
}

func (that *Engine) execute(ctx context.Context, db sql.DB, last string) error {
	var ms migrations
	for _, m := range that.migrations {
		ms = append(ms, m)
	}
	sort.Sort(ms)

	for _, m := range ms {
		if m.sequence <= last {
			continue
		}

		err := m.action(ctx, db)
		if err != nil {
			return core.WrapError(fmt.Sprintf("migration action: %s", m.sequence), err)
		}

		err = that.setMigration(ctx, db, m.sequence)
		if err != nil {
			return core.WrapError(fmt.Sprintf("setMigration: %s", m.sequence), err)
		}
	}

	return nil
}

func (that *Engine) getMigrationPoint(ctx context.Context, db sql.DB) (string, error) {
	migrated, err := that.getMigration(ctx, db)
	if err != nil {
		_, err := that.parameters.Initialize(ctx, db)
		if err != nil {
			return "", core.WrapError("bootstrap.Initialize", err)
		}

		return "", nil
	}

	return migrated, nil
}

func (that *Engine) getMigration(ctx context.Context, db sql.DB) (string, error) {
	val, err := that.parameters.GetParam(ctx, db, paramMigration, nil)
	if err != nil {
		return "", core.WrapError("getMigration", err)
	}

	var res string
	err = json.Unmarshal(val, &res)
	if err != nil {
		return "", core.WrapError("unmarshal", err)
	}

	return res, nil
}

func (that *Engine) setMigration(ctx context.Context, db sql.DB, value string) error {
	val, err := json.Marshal(value)
	if err != nil {
		return core.WrapError("marshal", err)
	}

	return that.parameters.SetParam(ctx, db, paramMigration, val)
}

func makeScriptAction(script exprs.Expression) MigrationAction {
	return func(ctx context.Context, scope sql.Scope) error {
		query := script.Build()
		_, err := scope.Exec(ctx, query.Code(), query.Args()...)
		return err
	}
}

func New(parameters Parameters) *Engine {
	return &Engine{
		migrations: make(map[string]*migration),
		parameters: parameters,
	}
}
