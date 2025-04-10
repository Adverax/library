package exprs

import (
	"fmt"
	"strings"
)

func AND(exprs ...BoolExpression) *BoolExpr {
	return VARIADIC("AND", exprs...)
}

func OR(exprs ...BoolExpression) *BoolExpr {
	return VARIADIC("OR", exprs...)
}

func NOT(expr BoolExpression) *BoolExpr {
	return evalBoolPrefix("NOT", expr)
}

func FALSE(expr Expression) *BoolExpr {
	return EQ(expr, EXPRESSION("0"))
}

func TRUE(expr Expression) *BoolExpr {
	return EQ(expr, EXPRESSION("1"))
}

func ALWAYS() *BoolExpr {
	return &BoolExpr{Expr: &Expr{code: "1"}}
}

func EQ(l, r Expression) *BoolExpr {
	return evalBoolInfix("=", l, r)
}

func NE(l, r Expression) *BoolExpr {
	return evalBoolInfix("!=", l, r)
}

func GT(l, r Expression) *BoolExpr {
	return evalBoolInfix(">", l, r)
}

func GE(l, r Expression) *BoolExpr {
	return evalBoolInfix(">=", l, r)
}

func LT(l, r Expression) *BoolExpr {
	return evalBoolInfix("<", l, r)
}

func LE(l, r Expression) *BoolExpr {
	return evalBoolInfix("<=", l, r)
}

func LIKE(expr, pattern Expression) *BoolExpr {
	return evalBoolInfix("LIKE", expr, pattern)
}

func ESCAPE(expr Expression, ch rune) *Expr {
	return CONCAT(
		expr,
		EXPRESSION(fmt.Sprintf(" ESCAPE '%s'", string(ch))),
	)
}

func NOTIN(expr Expression, values Expression) *BoolExpr {
	if isNil(expr) || isNil(values) {
		return nil
	}
	e := expr.Build()
	v := values.Build()
	return &BoolExpr{
		Expr: &Expr{
			code: fmt.Sprintf("%s NOT IN (%s)", e.code, v.code),
			args: append(e.args, v.args...),
		},
	}
}

func IN(expr Expression, values Expression) *BoolExpr {
	if isNil(expr) || isNil(values) {
		return nil
	}
	e := expr.Build()
	v := values.Build()
	return &BoolExpr{
		Expr: &Expr{
			code: fmt.Sprintf("%s IN (%s)", e.code, v.code),
			args: append(e.args, v.args...),
		},
	}
}

// CASE create a new expr with case clause
func CASE(defValue Expression, when ...Expression) *Expr {
	d := defValue.Build()

	var code []string
	var args []interface{}
	for _, w := range when {
		if w == nil {
			continue
		}
		e := w.Build()
		code = append(code, e.code)
		args = append(args, e.args...)
	}

	if len(code) == 0 {
		return d
	}

	return &Expr{
		code: fmt.Sprintf("CASE %s ELSE %s END", strings.Join(code, " "), d.code),
		args: append(args, d.args...),
	}
}

// WHEN create a new expr with when clause
func WHEN(cond *BoolExpr, expr Expression) *Expr {
	if isNil(cond) || isNil(expr) {
		return nil
	}
	c := cond.Build()
	e := expr.Build()
	return &Expr{
		code: fmt.Sprintf("WHEN %s THEN %s", c.code, e.code),
		args: append(c.args, e.args...),
	}
}

func BETWEEN(val, src, dst Expression) *BoolExpr {
	if isNil(val) || isNil(src) || isNil(dst) {
		return nil
	}
	v := val.Build()
	s := src.Build()
	d := dst.Build()
	return &BoolExpr{
		Expr: &Expr{
			code: fmt.Sprintf("(%s BETWEEN %s AND %s)", v.code, s.code, d.code),
			args: append(append(v.args, s.args...), d.args...),
		},
	}
}

func NULL() *Expr {
	return &Expr{code: "NULL"}
}

func ISNULL(expr Expression) *BoolExpr {
	return evalBoolSuffix("IS NULL", expr)
}

func ISNOTNULL(expr Expression) *BoolExpr {
	return evalBoolSuffix("IS NOT NULL", expr)
}

// WRAP create a new expr with wrapped code
func WRAP(expr Expression) *Expr {
	if expr == nil {
		return nil
	}

	e := expr.Build()
	return &Expr{code: fmt.Sprintf("(%s)", e.code), args: e.args}
}

// WRAPBOOL create a new bool expr with wrapped code
func WRAPBOOL(expr BoolExpression) *BoolExpr {
	if expr == nil {
		return nil
	}

	return &BoolExpr{Expr: WRAP(expr)}
}

// IF return t if cond is true. Otherwise f.
func IF(cond bool, t, f Expression) *Expr {
	if cond {
		if t == nil {
			return nil
		}
		return t.Build()
	}
	if f == nil {
		return nil
	}
	return f.Build()
}

// ALT return first non-nil expression
func ALT(exprs ...Expression) *Expr {
	for _, expr := range exprs {
		if expr != nil {
			e := expr.Build()
			if e != nil {
				return e
			}
		}
	}
	return nil
}

// OPTIONAL return first non-zero value
func OPTIONAL(values ...interface{}) *Expr {
	for _, v := range values {
		if !isZeroVal(v) {
			return &Expr{code: "?", args: []interface{}{v}}
		}
	}
	return nil
}

// COALESCE return first non-null value
func COALESCE(values ...interface{}) *Expr {
	for _, v := range values {
		if v != nil {
			return &Expr{code: "?", args: []interface{}{v}}
		}
	}
	return nil
}

// NULLABLE return null if value is zero. Otherwise itself.
// Function skips nil values.
func NULLABLE(value interface{}) *Expr {
	if value == nil {
		return nil
	}

	if isZeroVal(value) {
		value = nil
	}

	return &Expr{code: "?", args: []interface{}{value}}
}

// BOOLVALUE create a new expr with bool value
func BOOLVALUE(value bool) *BoolExpr {
	if value {
		return &BoolExpr{Expr: &Expr{code: "1"}}
	}
	return &BoolExpr{Expr: &Expr{code: "0"}}
}

// VALUE create a new expr with value
func VALUE(value interface{}) *Expr {
	return &Expr{code: "?", args: []interface{}{value}}
}

// VALUES convert slice of values to slice of interfaces
func VALUES[T any](values ...T) *Expr {
	if len(values) == 0 {
		return nil
	}

	var code []string
	var args []interface{}
	for _, v := range values {
		code = append(code, "?")
		args = append(args, v)
	}
	return &Expr{code: strings.Join(code, ", "), args: args}
}

// EXPRESSION create a new expr with code and args
func EXPRESSION(code string, args ...interface{}) *Expr {
	for _, v := range args {
		if v == nil {
			return nil
		}
	}

	return &Expr{code: code, args: args}
}

// PREFIX create a new expr with prefix
func PREFIX(op string, expr Expression) *Expr {
	if isNil(expr) {
		return nil
	}

	e := expr.Build()
	return &Expr{
		code: fmt.Sprintf("%s %s", op, e.code),
		args: e.args,
	}
}

// SUFFIX create a new expr with suffix
func SUFFIX(op string, expr Expression) *Expr {
	if isNil(expr) {
		return nil
	}

	e := expr.Build()
	return &Expr{
		code: fmt.Sprintf("%s %s", e.code, op),
		args: e.args,
	}
}

// MERGE create a new expr with merged expressions with delimiter
func MERGE(delim string, exprs ...Expression) *Expr {
	var code []string
	var args []interface{}
	for _, expr := range exprs {
		if expr == nil {
			continue
		}
		e := expr.Build()
		code = append(code, e.code)
		args = append(args, e.args...)
	}
	return &Expr{
		code: strings.Join(code, delim),
		args: args,
	}
}

// CONCAT create a new expr with concatenated expressions
func CONCAT(exprs ...Expression) *Expr {
	return MERGE("", exprs...)
}

// VARIADIC create a new expr with variadic operator
func VARIADIC(op string, exprs ...BoolExpression) *BoolExpr {
	var res *Expr
	var steps int
	for _, expr := range exprs {
		if isNil(expr) {
			continue
		}

		rr := newExpr(expr.BoolExpression())
		steps++
		if steps == 1 {
			res = rr
			continue
		}

		if steps == 2 {
			res.code = fmt.Sprintf("(%s)", res.code)
		}

		res = &Expr{
			code: fmt.Sprintf("%s %s (%s)", res.code, op, rr.Code()),
			args: append(res.args, rr.args...),
		}
	}

	if res == nil {
		return nil
	}

	return &BoolExpr{Expr: res}
}

// PREDICATE return defValue if expr is nil. Otherwise expr.
func PREDICATE(expr *BoolExpr, defValue bool) *BoolExpr {
	if expr == nil {
		return BOOLVALUE(defValue)
	}

	e := expr.Build()
	if e == nil {
		return BOOLVALUE(defValue)
	}

	return &BoolExpr{Expr: e}
}

// NULLIF create a new expr with nullif clause
func NULLIF(e Expression, val Expression) *Expr {
	if isNil(e) || isNil(val) {
		return nil
	}

	ee := e.Build()
	vv := val.Build()
	return &Expr{
		code: fmt.Sprintf("NULLIF(%s, %s)", ee.code, vv.code),
		args: append(ee.args, vv.args...),
	}
}

// Append add new unique expressions to the list
func Append(list Expressions, exprs ...Expression) []Expression {
	for _, expr := range exprs {
		if expr == nil {
			continue
		}
		if list.IsUnique(expr) {
			list = append(list, expr)
		}
	}
	return list
}

// AppendBool add new unique expressions to the list
func AppendBool(list BoolExpressions, exprs ...BoolExpression) []BoolExpression {
	for _, expr := range exprs {
		if expr == nil {
			continue
		}
		if list.IsUnique(expr) {
			list = append(list, expr)
		}
	}
	return list
}

// BooleansToExpressions convert bool expressions to expressions
func BooleansToExpressions(bools []BoolExpression) Expressions {
	var res Expressions
	for _, b := range bools {
		res = append(res, b)
	}
	return res
}

type Order struct {
	field string
	desc  bool
}

func (that *Order) Field() string {
	return that.field
}

func (that *Order) Desc() bool {
	return that.desc
}

func ASC(field string) *Order {
	return &Order{field: field, desc: false}
}

func DESC(field string) *Order {
	return &Order{field: field, desc: true}
}
