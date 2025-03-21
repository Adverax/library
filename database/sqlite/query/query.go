package query

import (
	"context"
	"fmt"
	"github.com/adverax/library/core"
	"github.com/adverax/library/database/sqlite/sql"
	"github.com/adverax/library/exprs"
	"github.com/adverax/library/types/json"
	"reflect"
	"strings"
)

// Построитель запросов для базы данных
// Позволяет строить запросы на языке Code с помощью методов и выполнять их в базе данных
// Поддерживает
// - запросы SELECT, INSERT, UPDATE, DELETE
// - операторы WHERE, AND, OR, NOT, IN, BETWEEN, LIKE
// - операторы сравнения =, !=, >, >=, <, <=
// - операторы сортировки ORDER BY, GROUP BY
// - операторы LIMIT, OFFSET
// - подзапросы
// Выгоды от использования этого пакета:
// - уменьшение количества кода и повышение его читаемости за счет написания более выразительного и недетерминированного кода
// - уменьшение количества ошибок за счет подстановки значений непосредственно по месту их использования
// - улучшение читаемости кода за счет структурирования запросов с использованием стандартного форматировщика языка

const (
	indent = "  "
)

type Expression = exprs.Expression

type BoolExpression = exprs.BoolExpression

type Expressions = exprs.Expressions

type BoolExpressions = exprs.BoolExpressions

type Expr = exprs.Expr

type BoolExpr = exprs.BoolExpr

type Order = exprs.Order

type Setter interface {
	Build() Expressions
	Set(key string, val Expression) Setter
	SetAll(values map[string]Expression) Setter
	SetSpecification(specification interface{}) Setter
}

type setter struct {
	aSet Expressions
}

func NewSetter() Setter {
	return &setter{}
}

func (that *setter) Build() Expressions {
	return that.aSet
}

func (that *setter) SetAll(values map[string]Expression) Setter {
	for key, val := range values {
		that.Set(key, val)
	}
	return that
}

func (that *setter) Set(key string, val Expression) Setter {
	if core.IsNil(val) {
		return that
	}

	v := val.Build()
	that.aSet = append(
		that.aSet,
		exprs.New(fmt.Sprintf("%s = %s", key, v.Code()), v.Args()),
	)

	return that
}

func (that *setter) SetSpecification(specification interface{}) Setter {
	setSpecification(specification, that, false)
	return that
}

type where struct {
	aWhere [][]BoolExpression
}

func (that *where) append(exprs ...BoolExpression) {
	if es := filter(exprs); len(es) > 0 {
		that.aWhere = append(that.aWhere, es)
	}
}

func (that *where) build(expr Expression) *Expr {
	list := make(Expressions, 0, len(that.aWhere))
	for _, cs := range that.aWhere {
		c := exprs.BooleansToExpressions(cs)
		list = append(list, clauseWhere.build(exprs.NONE, c...))
	}
	return clauseWhere2.build(expr, list...)
}

type FetchRequest interface {
	BuildFetchRequest() *Expr
}

type SelectRequest struct {
	where
	aDistinct bool
	aSelect   Expressions
	aFrom     DataSource
	aGroup    []string
	aOrder    []*Order
	aLimit    int64
	aOffset   int64
}

func NewSelect() *SelectRequest {
	return &SelectRequest{}
}

func (that *SelectRequest) Distinct() *SelectRequest {
	that.aDistinct = true
	return that
}

func (that *SelectRequest) GetSelect() Expressions {
	return that.aSelect
}

func (that *SelectRequest) GetFrom() DataSource {
	return that.aFrom
}

func (that *SelectRequest) GetGroup() []string {
	return that.aGroup
}

func (that *SelectRequest) GetOrder() []*Order {
	return that.aOrder
}

func (that *SelectRequest) GetLimit() int64 {
	return that.aLimit
}

func (that *SelectRequest) GetOffset() int64 {
	return that.aOffset
}

func (that *SelectRequest) Select(es ...Expression) *SelectRequest {
	that.aSelect = exprs.Append(that.aSelect, es...)
	return that
}

func (that *SelectRequest) SelectSpecification(specification interface{}) *SelectRequest {
	val := reflect.ValueOf(specification)
	if val.Kind() == reflect.Ptr {
		if val.IsNil() {
			return that
		}
		val = val.Elem()
	}

	if val.Kind() != reflect.Struct {
		return that
	}

	typ := val.Type()
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)

		// Skip not exported fields
		if field.PkgPath != "" {
			continue
		}

		ts := field.Tag.Get("sql")
		if ts == "-" {
			continue
		}
		tags := core.ParseTags(ts)

		var key string
		if n, ok := tags["name"]; ok {
			key = n
		} else {
			key = makeName(field.Name)
		}

		that.Select(FIELD(key))
	}
	return that
}

func (that *SelectRequest) From(ds DataSource) *SelectRequest {
	that.aFrom = ds
	return that
}

func (that *SelectRequest) Where(exprs ...BoolExpression) *SelectRequest {
	that.where.append(exprs...)
	return that
}

func (that *SelectRequest) WhereSpecification(specification interface{}) *SelectRequest {
	val := reflect.ValueOf(specification)
	if val.Kind() == reflect.Ptr {
		if val.IsNil() {
			return that
		}
		val = val.Elem()
	}

	if val.Kind() != reflect.Struct {
		return that
	}

	typ := val.Type()
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)

		// Skip not exported fields
		if field.PkgPath != "" {
			continue
		}

		ts := field.Tag.Get("sql")
		if ts == "-" {
			continue
		}
		tags := core.ParseTags(ts)

		if _, ok := tags["omitempty"]; ok {
			if val.Field(i).IsZero() {
				continue
			}
		}

		var key string
		if n, ok := tags["name"]; ok {
			key = n
		} else {
			key = makeName(field.Name)
		}

		var value interface{}
		if field.Type.Kind() == reflect.Ptr {
			if val.Field(i).IsNil() {
				continue
			}
			value = val.Field(i).Elem().Interface()
		} else {
			value = val.Field(i).Interface()
		}

		that.Where(exprs.EQ(FIELD(key), exprs.VALUE(value)))
	}

	return that
}

func (that *SelectRequest) Group(code ...string) *SelectRequest {
	for _, c := range code {
		if c == "" {
			continue
		}
		if contains(that.aGroup, c) {
			continue
		}
		that.aGroup = append(that.aGroup, c)
	}
	return that
}

func (that *SelectRequest) Order(orders ...*Order) *SelectRequest {
	for _, o := range orders {
		if o == nil {
			continue
		}
		that.aOrder = append(that.aOrder, o)
	}
	return that
}

func (that *SelectRequest) Limit(limit int64) *SelectRequest {
	that.aLimit = limit
	return that
}

func (that *SelectRequest) Offset(offset int64) *SelectRequest {
	that.aOffset = offset
	return that
}

func (that *SelectRequest) BuildFetchRequest() *Expr {
	return that.Build()
}

func (that *SelectRequest) Build() *Expr {
	if len(that.aSelect) == 0 {
		return exprs.NONE
	}

	if core.IsNil(that.aFrom) {
		return exprs.NONE
	}

	expr := exprs.New("SELECT", nil)
	if that.aDistinct {
		expr = exprs.SUFFIX("DISTINCT", expr)
	}

	expr = clauseSelect.build(expr, that.aSelect...)
	expr = exprs.CONCAT(expr, exprs.PREFIX("\nFROM\n", that.aFrom.BuildDataSource()))
	expr = that.where.build(expr)
	expr = clauseGroup.buildString(expr, that.aGroup...)
	expr = clauseOrder.buildOrder(expr, that.aOrder...)
	if that.aOffset > 0 {
		expr = clauseOffset.build(expr, exprs.New(fmt.Sprintf("%d", that.aOffset), nil))
	}
	if that.aLimit > 0 {
		expr = clauseLimit.build(expr, exprs.New(fmt.Sprintf("%d", that.aLimit), nil))
	}

	return expr
}

func (that *SelectRequest) Query(ctx context.Context, scope sql.Scope) (sql.Rows, error) {
	request := that.Build()
	return scope.Query(ctx, request.Code(), request.Args()...)
}

func (that *SelectRequest) QueryRow(ctx context.Context, scope sql.Scope) sql.Row {
	request := that.Build()
	return scope.QueryRow(ctx, request.Code(), request.Args()...)
}

func (that *SelectRequest) Read(ctx context.Context, source sql.Source, reader func(sql.Scanner) error) error {
	request := that.Build()
	return sql.Read(ctx, source, reader, request.Code(), request.Args()...)
}

func (that *SelectRequest) ReadRow(ctx context.Context, source sql.Source, reader func(sql.Row) error) error {
	request := that.Build()
	return sql.ReadRow(ctx, source, reader, request.Code(), request.Args()...)
}

func (that *SelectRequest) Prepare(ctx context.Context, scope sql.Scope) (sql.Stmt, error) {
	request := that.Build()
	return scope.Prepare(ctx, request.Code())
}

type UpdateRequest struct {
	where
	aFrom DataSource
	setter
	table string
}

func NewUpdate(table string) *UpdateRequest {
	return &UpdateRequest{table: table}
}

func (that *UpdateRequest) GetSetter() Setter {
	return &that.setter
}

func (that *UpdateRequest) Set(key string, val Expression) *UpdateRequest {
	that.setter.Set(key, val)
	return that
}

func (that *UpdateRequest) SetAll(values map[string]Expression) *UpdateRequest {
	that.setter.SetAll(values)
	return that
}

func (that *UpdateRequest) SetSpecification(specification interface{}) *UpdateRequest {
	that.setter.SetSpecification(specification)
	return that
}

func (that *UpdateRequest) Where(exprs ...BoolExpression) *UpdateRequest {
	that.where.append(exprs...)
	return that
}

func (that *UpdateRequest) From(ds DataSource) *UpdateRequest {
	that.aFrom = ds
	return that
}

func (that *UpdateRequest) Build() *Expr {
	if len(that.setter.aSet) == 0 {
		return exprs.NONE
	}

	expr := exprs.New(fmt.Sprintf("UPDATE %s\nSET\n", that.table), nil)
	expr = clauseUpdate.build(expr, that.setter.aSet...)
	if that.aFrom != nil {
		expr = exprs.CONCAT(expr, exprs.PREFIX("\nFROM\n", that.aFrom.BuildDataSource()))
	}
	expr = that.where.build(expr)

	return expr
}

func (that *UpdateRequest) Exec(ctx context.Context, source sql.Source) (sql.Result, error) {
	scope := source.Scope(ctx)
	request := that.Build()
	return scope.Exec(ctx, request.Code(), request.Args()...)
}

func (that *UpdateRequest) Prepare(ctx context.Context, source sql.Source) (sql.Stmt, error) {
	scope := source.Scope(ctx)
	request := that.Build()
	return scope.Prepare(ctx, request.Code())
}

type onConflict struct {
	setter
	index []string
	verb  string
}

type insertRequestSetter struct {
	columns []string
	values  []Expressions
}

func (that *insertRequestSetter) Build() Expressions {
	return nil
}

func (that *insertRequestSetter) BuildArguments(values map[string]interface{}) []interface{} {
	var args []interface{}
	for _, column := range that.columns {
		if val, ok := values[column]; ok {
			args = append(args, val)
		} else {
			args = append(args, nil)
		}
	}
	return args
}

func (that *insertRequestSetter) SetSpecification(specification interface{}) Setter {
	setSpecification(specification, that, false)
	return that
}

func (that *insertRequestSetter) Set(key string, value Expression) Setter {
	if core.IsNil(value) {
		return that
	}

	that.columns = append(that.columns, key)
	if len(that.values) == 0 {
		that.values = append(that.values, Expressions{})
	}
	vs := that.values[0]
	that.values[0] = append(vs, value)
	return that
}

func (that *insertRequestSetter) SetAll(values map[string]Expression) Setter {
	for key, val := range values {
		that.Set(key, val)
	}
	return that
}

type InsertRequest struct {
	insertRequestSetter
	table    string
	ignore   bool
	dataset  FetchRequest
	conflict *onConflict
}

func NewInsert(table string) *InsertRequest {
	return &InsertRequest{table: table}
}

func (that *InsertRequest) GetSetter() Setter {
	return &that.insertRequestSetter
}

func (that *InsertRequest) OnConflict(verb string, index []string, sets Setter) *InsertRequest {
	that.conflict = &onConflict{index: index, verb: verb, setter: setter{aSet: sets.Build()}}
	return that
}

func (that *InsertRequest) OrIgnore() *InsertRequest {
	that.ignore = true
	return that
}

func (that *InsertRequest) Set(key string, value Expression) *InsertRequest {
	that.insertRequestSetter.Set(key, value)
	return that
}

func (that *InsertRequest) SetSpecification(specification interface{}) *InsertRequest {
	that.insertRequestSetter.SetSpecification(specification)
	return that
}

func (that *InsertRequest) Columns(columns ...string) *InsertRequest {
	that.columns = append(that.columns, columns...)
	return that
}

func (that *InsertRequest) Values(values ...Expression) *InsertRequest {
	that.values = append(that.values, values)
	return that
}

func (that *InsertRequest) Select(dataset FetchRequest) *InsertRequest {
	that.dataset = dataset
	return that
}

func (that *InsertRequest) Build() *Expr {
	if that.table == "" {
		return exprs.NONE
	}

	if len(that.columns) == 0 {
		return exprs.NONE
	}

	if that.dataset == nil {
		if len(that.values) == 0 {
			return exprs.NONE
		}
	}

	var ignore string
	if that.ignore {
		ignore = "OR IGNORE "
	}
	expr := clauseInsert.buildString(exprs.NONE, that.columns...)
	expr = exprs.New(
		fmt.Sprintf("INSERT %sINTO %s (%s)\n", ignore, that.table, expr.Code()),
		expr.Args(),
	)
	if that.dataset != nil {
		e := that.dataset.BuildFetchRequest()
		expr = exprs.New(
			expr.Code()+e.Code(),
			append(expr.Args(), e.Args()...),
		)
	} else {
		var rows []string
		var args []interface{}
		for _, row := range that.values {
			var vals []string
			for _, v := range row {
				vv := v.Build()
				vals = append(vals, vv.Code())
				args = append(args, vv.Args()...)
			}
			rows = append(rows, "("+strings.Join(vals, ", ")+")")
		}
		expr = exprs.New(
			expr.Code()+"VALUES\n"+strings.Join(rows, ",\n"),
			append(expr.Args(), args...),
		)
	}

	if that.conflict != nil {
		expr = exprs.New(
			expr.Code()+"\nON CONFLICT ("+strings.Join(that.conflict.index, ", ")+") DO "+that.conflict.verb,
			expr.Args(),
		)
		expr = clauseSet.build(expr, that.conflict.aSet...)
	}

	return expr
}

func (that *InsertRequest) Exec(ctx context.Context, source sql.Source) (sql.Result, error) {
	scope := source.Scope(ctx)
	request := that.Build()
	return scope.Exec(ctx, request.Code(), request.Args()...)
}

func (that *InsertRequest) Prepare(ctx context.Context, scope sql.Scope) (sql.Stmt, error) {
	request := that.Build()
	return scope.Prepare(ctx, request.Code())
}

type ValuesRequest struct {
	columns []string
	values  []Expressions
	alias   string
}

func NewValues(columns ...string) *ValuesRequest {
	return &ValuesRequest{columns: columns}
}

func (that *ValuesRequest) WithAlias(alias string) *ValuesRequest {
	that.alias = alias
	return that
}

func (that *ValuesRequest) Values(values ...Expression) *ValuesRequest {
	that.values = append(that.values, values)
	return that
}

func (that *ValuesRequest) Rows(rows ...Expressions) *ValuesRequest {
	that.values = append(that.values, rows...)
	return that
}

func (that *ValuesRequest) BuildFetchRequest() *Expr {
	return that.Build()
}

func (that *ValuesRequest) Build() *Expr {
	var values []Expression
	for _, row := range that.values {
		vs := exprs.CONCAT(
			exprs.EXPRESSION("("),
			exprs.MERGE(", ", row...),
			exprs.EXPRESSION(")"),
		)
		values = append(values, vs)
	}

	var columns []exprs.Expression
	for i, column := range that.columns {
		columns = append(columns, exprs.EXPRESSION(fmt.Sprintf("column%d AS %s", i+1, column)))
	}

	result := exprs.CONCAT(
		exprs.EXPRESSION("SELECT "),
		exprs.MERGE(", ", columns...),
		exprs.EXPRESSION(" FROM (VALUES "),
		exprs.MERGE(", ", values...),
		exprs.EXPRESSION(")"),
	)

	//result := exprs.CONCAT(
	//	exprs.EXPRESSION("WITH cte("+strings.Join(that.columns, ", ")+") as (VALUES "),
	//	exprs.MERGE(", ", values...),
	//	exprs.EXPRESSION(") select * from cte"),
	//)

	if that.alias == "" {
		return result
	}

	return exprs.CONCAT(
		exprs.EXPRESSION("("),
		result,
		exprs.EXPRESSION(") AS "+that.alias),
	)
}

type DeleteRequest struct {
	where
	table string
}

func NewDelete(table string) *DeleteRequest {
	return &DeleteRequest{table: table}
}

func (that *DeleteRequest) Where(exprs ...BoolExpression) *DeleteRequest {
	that.where.append(exprs...)
	return that
}

func (that *DeleteRequest) Build() *Expr {
	if that.table == "" {
		return exprs.NONE
	}

	expr := exprs.New("DELETE FROM "+that.table, nil)
	expr = that.where.build(expr)
	return expr
}

func (that *DeleteRequest) Exec(ctx context.Context, source sql.Source) (sql.Result, error) {
	scope := source.Scope(ctx)
	request := that.Build()
	return scope.Exec(ctx, request.Code(), request.Args()...)
}

func (that *DeleteRequest) Prepare(ctx context.Context, source sql.Source) (sql.Stmt, error) {
	scope := source.Scope(ctx)
	request := that.Build()
	return scope.Prepare(ctx, request.Code())
}

// ALIAS create a new expr with alias
func ALIAS(expr Expression, alias string) *Expr {
	e := expr.Build()
	return exprs.New(fmt.Sprintf("%s AS %s", e.Code(), alias), e.Args())
}

// FIELD create a new expr with column name
func FIELD(name string) *Expr {
	return exprs.New(name, nil)
}

type DataSource interface {
	Expression
	BuildDataSource() *Expr
}

type Dataset struct {
	exprs.CustomExpr
	alias  string
	source Expression
	conds  []BoolExpression
}

func (that *Dataset) WithAlias(alias string) *Dataset {
	that.alias = alias
	return that
}

func (that *Dataset) On(exprs ...BoolExpression) *Dataset {
	that.conds = append(that.conds, filter(exprs)...)
	return that
}

func (that *Dataset) Build() *Expr {
	return that.BuildDataSource()
}

func (that *Dataset) BuildDataSource() *Expr {
	source := that.source.Build()
	if source == nil {
		return nil
	}

	if that.alias != "" {
		source = exprs.SUFFIX("AS "+that.alias, source)
	}

	var criteria *BoolExpr
	if len(that.conds) > 0 {
		criteria = exprs.VARIADIC("AND", that.conds...)
	}

	if criteria != nil {
		source = exprs.New(
			fmt.Sprintf("%s ON %s", source.Code(), criteria.Code()),
			append(source.Args(), criteria.Args()...),
		)
	}

	return source
}

// TABLE create a new dataset
func TABLE(table string) *Dataset {
	return &Dataset{source: exprs.New(table, nil)}
}

// DATASET create a new dataset
func DATASET(source Expression) *Dataset {
	return &Dataset{source: source}
}

// SUBQUERY create a new expr with subquery
func SUBQUERY(req FetchRequest) *Dataset {
	return &Dataset{source: exprs.WRAP(req.BuildFetchRequest())}
}

type datasetEntry struct {
	verb string
	item DataSource
}

type Datasets struct {
	exprs.CustomExpr
	entries []*datasetEntry
}

func (that *Datasets) append(entry *datasetEntry) *Datasets {
	that.entries = append(that.entries, entry)
	return that
}

func (that *Datasets) InnerJoin(datasource DataSource) *Datasets {
	if core.IsNil(datasource) {
		return that
	}

	return that.append(&datasetEntry{verb: "INNER JOIN", item: datasource})
}

func (that *Datasets) LeftJoin(datasource DataSource) *Datasets {
	if core.IsNil(datasource) {
		return that
	}

	return that.append(&datasetEntry{verb: "LEFT JOIN", item: datasource})
}

func (that *Datasets) RightJoin(datasource DataSource) *Datasets {
	if core.IsNil(datasource) {
		return that
	}

	return that.append(&datasetEntry{verb: "RIGHT JOIN", item: datasource})
}

func (that *Datasets) Append(datasets *Datasets) {
	if core.IsNil(datasets) {
		return
	}

	if len(datasets.entries) == 0 {
		return
	}

	that.entries = append(that.entries, datasets.entries...)
}

func (that *Datasets) Build() *Expr {
	return that.BuildDataSource()
}

func (that *Datasets) BuildDataSource() *Expr {
	if len(that.entries) == 0 {
		return nil
	}

	var code []string
	var args []interface{}
	var es Expressions
	for _, item := range that.entries {
		e := item.item.BuildDataSource()
		if item.verb != "" {
			e = exprs.PREFIX(item.verb, e)
		}
		if es.IsUnique(e) {
			code = append(code, e.Code())
			args = append(args, e.Args()...)
			es = append(es, e)
		}
	}

	return exprs.New(strings.Join(code, "\n"), args)
}

// DATASETS create a new datasets
func DATASETS(dataset DataSource) *Datasets {
	if dataset == nil {
		return &Datasets{}
	}

	return &Datasets{
		entries: []*datasetEntry{
			{item: dataset},
		},
	}
}

// COLLATE create a new expr with collate
func COLLATE(expr Expression, collate string) *Expr {
	e := expr.Build()
	return exprs.New(fmt.Sprintf("%s COLLATE %s", e.Code(), collate), e.Args())
}

func filter(exprs []BoolExpression) []BoolExpression {
	var res []BoolExpression
	for _, expr := range exprs {
		if core.IsNil(expr) {
			continue
		}
		res = append(res, expr)
	}
	return res
}

func newExpr(expr Expression) *Expr {
	if core.IsNil(expr) {
		return nil
	}

	e := expr.Build()
	return exprs.New(e.Code(), e.Args())
}

func doIndent(s string, prefix string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = prefix + line
	}
	return strings.Join(lines, "\n")
}

type clause struct {
	prefix string
	suffix string
	delim  string
	format string
}

func (that *clause) build(org Expression, es ...Expression) *Expr {
	res := newExpr(org)

	if len(es) == 0 {
		return res
	}

	var clauses []string
	var args []interface{}
	for _, e := range es {
		vv := e.Build()
		clauses = append(clauses, fmt.Sprintf(that.format, vv.Code()))
		args = append(args, vv.Args()...)
	}

	return exprs.New(
		res.Code()+that.prefix+strings.Join(clauses, that.delim)+that.suffix,
		append(res.Args(), args...),
	)
}

func (that *clause) buildString(org Expression, values ...string) *Expr {
	if len(values) == 0 {
		return newExpr(org)
	}

	clauses := make([]string, 0, len(values))
	for _, v := range values {
		clauses = append(clauses, fmt.Sprintf(that.format, v))
	}

	o := org.Build()
	return exprs.New(
		o.Code()+that.prefix+strings.Join(clauses, that.delim)+that.suffix,
		o.Args(),
	)
}

func (that *clause) buildOrder(org Expression, orders ...*Order) *Expr {
	if len(orders) == 0 {
		return newExpr(org)
	}

	var clauses []string
	for _, v := range orders {
		field := v.Field()
		if v.Desc() {
			field += " DESC"
		}
		clauses = append(clauses, fmt.Sprintf(that.format, field))
	}

	o := org.Build()
	return exprs.New(
		o.Code()+that.prefix+strings.Join(clauses, that.delim)+that.suffix,
		o.Args(),
	)
}

var (
	clauseCriteria = &clause{
		prefix: "",
		suffix: "",
		format: "(%s)",
		delim:  " AND ",
	}

	clauseWhere = &clause{
		prefix: "(",
		suffix: ")",
		format: "%s",
		delim:  " AND\n",
	}

	clauseWhere2 = &clause{
		prefix: "\nWHERE\n",
		suffix: "",
		format: indent + "%s",
		delim:  " AND\n",
	}

	clauseSelect = &clause{
		prefix: "\n",
		suffix: "",
		format: indent + "%s",
		delim:  ",\n",
	}

	clauseFrom = &clause{
		prefix: "\nFROM\n",
		suffix: "",
		format: indent + "%s",
		delim:  "\n",
	}

	clauseLimit = &clause{
		prefix: "\nLIMIT ",
		suffix: "",
		format: "%s",
		delim:  "",
	}

	clauseOffset = &clause{
		prefix: "\nOFFSET ",
		suffix: "",
		format: "%s",
		delim:  "",
	}

	clauseGroup = &clause{
		prefix: "\nGROUP BY\n",
		suffix: "",
		format: indent + "%s",
		delim:  ", ",
	}

	clauseOrder = &clause{
		prefix: "\nORDER BY\n" + indent,
		suffix: "",
		format: "%s",
		delim:  ", ",
	}

	clauseInsert = &clause{
		prefix: "",
		suffix: "",
		format: "%s",
		delim:  ", ",
	}

	clauseUpdate = &clause{
		prefix: "",
		suffix: "",
		format: " %s",
		delim:  ",\n",
	}

	clauseSet = &clause{
		prefix: "\nSET\n",
		suffix: "",
		format: indent + "%s",
		delim:  ",\n",
	}
)

func contains(list []string, item string) bool {
	for _, v := range list {
		if v == item {
			return true
		}
	}
	return false
}

type Saver interface {
	SaveTo(setter Setter) error
}

func makeName(name string) string {
	if len(name) == 0 {
		return name
	}

	if name[0] >= 'A' && name[0] <= 'Z' {
		return strings.ToLower(name)
	}

	return name
}

// setSpecification - Установка полей из specification в setter
// specification должен быть структурой с опциональными тэгами sql.
// Поля с тэгом sql:"name" будут установлены в setter с именем "name"
// Поля с тэгом omitempty будут проигнорированы, если они имеют дефолтное значение.
// Поля без тэга sql будут установлены в setter с именами по-умолчанию.
// Поля с тэгом sql:"-" будут проигнорированы
// Структуризация данных не предусматривается
func setSpecification(specification interface{}, setter Setter, skipNoWhere bool) {
	if val := reflect.ValueOf(specification); val.Kind() == reflect.Slice {
		for i := 0; i < val.Len(); i++ {
			setSpecification(val.Index(i).Interface(), setter, skipNoWhere)
		}
		return
	}

	if s, ok := specification.(Saver); ok {
		_ = s.SaveTo(setter)
		return
	}

	val := reflect.ValueOf(specification)
	if val.Kind() == reflect.Ptr {
		if val.IsNil() {
			return
		}
		val = val.Elem()
	}

	if val.Kind() != reflect.Struct {
		return
	}

	typ := val.Type()
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)

		// Skip not exported fields
		if field.PkgPath != "" {
			continue
		}

		var key string
		var value interface{}

		ts := field.Tag.Get("sql")
		if ts == "-" {
			continue
		}
		tags := core.ParseTags(ts)

		if skipNoWhere {
			if _, ok := tags["nowhere"]; !ok {
				continue
			}
		}

		if n, ok := tags["name"]; ok {
			key = n
		} else {
			key = makeName(field.Name)
		}

		var tpExpr *Expr
		if field.Type == reflect.TypeOf(tpExpr) {
			if val.Field(i).IsNil() {
				continue
			}
			value = val.Field(i).Interface()
		} else {
			if fn, ok := tags["get"]; ok {
				// Use getter
				getter := val.Addr().MethodByName(fn)
				if !getter.IsValid() {
					continue
				}
				typ := getter.Type()
				if typ.NumIn() > 0 {
					continue
				}
				if typ.NumOut() != 1 {
					continue
				}
				if typ.Out(0).Kind() != reflect.Ptr {
					continue
				}
				res := getter.Call([]reflect.Value{})
				value = res[0].Interface()
			} else {
				// Use field value
				if field.Type.Kind() == reflect.Ptr {
					if val.Field(i).IsNil() {
						continue
					}
					value = val.Field(i).Elem().Interface()
				} else {
					value = val.Field(i).Interface()
				}
			}

			if _, ok := tags["omitempty"]; ok {
				if core.IsZeroVal(value) {
					continue
				}
			}
		}

		if v, ok := value.(Expression); ok {
			setter.Set(key, v)
		} else {
			setter.Set(key, exprs.VALUE(value))
		}
	}
}

// MergeSpecifications - Объединение двух структур
func MergeSpecifications(dst, src interface{}) {
	valA := reflect.ValueOf(dst)
	valB := reflect.ValueOf(src)

	if valA.Kind() != reflect.Ptr || valB.Kind() != reflect.Ptr {
		return
	}

	if valA.IsNil() || valB.IsNil() {
		return
	}

	valA = valA.Elem()
	valB = valB.Elem()

	if valA.Kind() != reflect.Struct || valB.Kind() != reflect.Struct {
		return
	}

	if valA.Type() != valB.Type() {
		return
	}

	for i := 0; i < valA.NumField(); i++ {
		fieldA := valA.Field(i)
		fieldB := valB.Field(i)

		if fieldA.Kind() != reflect.Ptr {
			continue
		}

		if fieldB.IsNil() {
			continue
		}

		if valA.Type().Field(i).PkgPath != "" {
			continue
		}

		ts := valA.Type().Field(i).Tag.Get("sql")
		if ts == "-" {
			continue
		}

		tags := core.ParseTags(ts)
		if _, ok := tags["nomerge"]; ok {
			continue
		}

		if _, ok := tags["omitempty"]; ok {
			if fieldB.Elem().IsZero() {
				continue
			}
		}

		fieldA.Set(reflect.New(fieldA.Type().Elem()))
		fieldA.Elem().Set(fieldB.Elem())
	}
}

func ShadowString(m json.Map, key string, value *string) *string {
	if value == nil || *value == "" {
		if m.Contains(key) {
			reserve, _ := m.GetString(context.Background(), key, "")
			return &reserve
		}

		return nil
	}

	_ = m.SetString(context.Background(), key, *value)
	return value
}

func ShadowInteger(m json.Map, key string, value *int64) *int64 {
	if value == nil || *value == 0 {
		if m.Contains(key) {
			reserve, _ := m.GetInteger(context.Background(), key, 0)
			return &reserve
		}

		return nil
	}

	_ = m.SetInteger(context.Background(), key, *value)
	return value
}

func ShadowFloat(m json.Map, key string, value *float64) *float64 {
	if value == nil || *value == 0 {
		if m.Contains(key) {
			reserve, _ := m.GetFloat(context.Background(), key, 0)
			return &reserve
		}

		return nil
	}

	_ = m.SetFloat(context.Background(), key, *value)
	return value
}

func ShadowBool(m json.Map, key string, value *bool) *bool {
	if value == nil {
		if m.Contains(key) {
			reserve, _ := m.GetBoolean(context.Background(), key, false)
			return &reserve
		}

		return nil
	}

	_ = m.SetBoolean(context.Background(), key, *value)
	return value
}

func ShadowExpr(m json.Map, doc *exprs.Expr, key string, value *exprs.Expr) (field *exprs.Expr, doc2 *exprs.Expr) {
	if value == nil {
		if m.Contains(key) {
			reserve, _ := m.GetProperty(context.Background(), key)
			return exprs.VALUE(reserve), doc
		}

		return nil, doc
	}

	doc2 = exprs.New(
		fmt.Sprintf(`json_set(?, '%s', %s)`, MakeJsonKey(key), value.Code()),
		append(doc.Args(), value.Args()...),
	)

	return value, doc2
}

func MakeJsonKey(key string) string {
	if key == "" {
		return ""
	}
	if strings.HasPrefix(key, "$.") {
		return key
	}
	return "$." + key
}
