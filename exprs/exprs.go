package exprs

import (
	"fmt"
)

type Expression interface {
	Build() *Expr
}

type Expressions []Expression

func (that Expressions) Build() *Expr {
	return CONCAT(that...)
}

func (that Expressions) IsUnique(expr Expression) bool {
	for _, e := range that {
		if isEqual(e, expr) {
			return false
		}
	}
	return true
}

type BoolExpression interface {
	Expression
	BoolExpression() *Expr
}

type BoolExpressions []BoolExpression

func (that BoolExpressions) IsUnique(expr BoolExpression) bool {
	for _, e := range that {
		if isEqual(e, expr) {
			return false
		}
	}
	return true
}

var NONE = new(Expr)

type CustomExpr struct{}

type Expr struct {
	CustomExpr
	code string
	args []interface{}
}

func New(code string, args []interface{}) *Expr {
	return &Expr{code: code, args: args}
}

func NewWithValues(code string, values ...interface{}) *Expr {
	return &Expr{code: code, args: values}
}

func NewBoolExpr(expr *Expr) *BoolExpr {
	return &BoolExpr{Expr: expr}
}

func (that *Expr) Build() *Expr {
	return that
}

func (that *Expr) Code() string {
	return that.code
}

func (that *Expr) Args() []interface{} {
	return that.args
}

func (that *Expr) WRAP(code string, argsl, argsr []interface{}) *Expr {
	if that == nil {
		return nil
	}

	for _, v := range argsl {
		if v == nil {
			return nil
		}
	}

	for _, v := range argsr {
		if v == nil {
			return nil
		}
	}

	return &Expr{code: fmt.Sprintf(code, that.code), args: append(append(argsl, that.args...), argsr...)}
}

type BoolExpr struct {
	*Expr
}

func (that *BoolExpr) BoolExpression() *Expr {
	return that.Expr
}
