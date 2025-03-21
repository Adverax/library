package exprs

import (
	"fmt"
	"reflect"
)

// IsZeroVal check if any type is its zero value
func isZeroVal(x interface{}) bool {
	return x == nil || reflect.DeepEqual(x, reflect.Zero(reflect.TypeOf(x)).Interface())
}

func evalInfix(op string, l, r Expression) *Expr {
	if isNil(l) || isNil(r) {
		return nil
	}

	ll := l.Build()
	rr := r.Build()
	return &Expr{
		code: fmt.Sprintf("%s %s %s", ll.code, op, rr.code),
		args: append(ll.args, rr.args...),
	}
}

func evalBoolPrefix(op string, expr BoolExpression) *BoolExpr {
	if isNil(expr) {
		return nil
	}

	return &BoolExpr{
		Expr: PREFIX(op, expr.BoolExpression()),
	}
}

func evalBoolSuffix(op string, expr Expression) *BoolExpr {
	if isNil(expr) {
		return nil
	}

	return &BoolExpr{
		Expr: SUFFIX(op, expr),
	}
}

func evalBoolInfix(op string, l, r Expression) *BoolExpr {
	if isNil(l) || isNil(r) {
		return nil
	}

	return &BoolExpr{
		Expr: evalInfix(op, l, r),
	}
}

func newExpr(expr Expression) *Expr {
	if isNil(expr) {
		return nil
	}

	e := expr.Build()
	return &Expr{
		code: e.code,
		args: e.args,
	}
}

func isNil(v interface{}) bool {
	if v == nil {
		return true
	}
	val := reflect.ValueOf(v)
	switch val.Kind() {
	case reflect.Chan, reflect.Func, reflect.Map, reflect.Pointer, reflect.UnsafePointer, reflect.Interface, reflect.Slice:
		return val.IsNil()
	}
	return false
}

func isEqual(a, b interface{}) bool {
	return reflect.DeepEqual(a, b)
}
