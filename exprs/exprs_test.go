package exprs

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestRequest_Primitives(t *testing.T) {
	var NULL interface{}

	type Test struct {
		name     string
		expr     Expression
		expected *Expr
	}

	tests := []Test{
		// VALUE
		{
			name: "VALUE: must return expression",
			expr: VALUE("a"),
			expected: &Expr{
				code: "?",
				args: []interface{}{"a"},
			},
		},

		// VALUES
		{
			name: "VALUES: list values must be joined",
			expr: VALUES("a", "b", "c"),
			expected: &Expr{
				code: "?, ?, ?",
				args: []interface{}{"a", "b", "c"},
			},
		},

		// WRAP
		{
			name: "EXPR.WRAP: must return expression",
			expr: EXPRESSION("sin(?)", "b").WRAP("cos(%s)", []interface{}{"a"}, []interface{}{"c"}),
			expected: &Expr{
				code: "cos(sin(?))",
				args: []interface{}{"a", "b", "c"},
			},
		},

		// EXPRESSION
		{
			name: "EXPRESSION: must return expression",
			expr: EXPRESSION("a = sin(?)", "b"),
			expected: &Expr{
				code: "a = sin(?)",
				args: []interface{}{"b"},
			},
		},

		// WRAP
		{
			name: "WRAP: must return expression",
			expr: WRAP(VALUE("a")),
			expected: &Expr{
				code: "(?)",
				args: []interface{}{"a"},
			},
		},
		{
			name:     "WRAP: wrap nil must return nil",
			expr:     WRAP(nil),
			expected: nil,
		},

		// AND
		{
			name: "AND: list values must be joined",
			expr: AND(
				EQ(VALUE("a"), VALUE("b")),
				EQ(VALUE("b"), VALUE("c")),
				EQ(VALUE("c"), VALUE("d")),
			),
			expected: &Expr{
				code: "(? = ?) AND (? = ?) AND (? = ?)",
				args: []interface{}{"a", "b", "b", "c", "c", "d"},
			},
		},

		{
			name: "AND: list values must be joined without NULL",
			expr: AND(
				EQ(VALUE("a"), VALUE("b")),
				nil,
				EQ(VALUE("c"), VALUE("d")),
			),
			expected: &Expr{
				code: "(? = ?) AND (? = ?)",
				args: []interface{}{"a", "b", "c", "d"},
			},
		},

		// OR
		{
			name: "OR: list values must be joined",
			expr: OR(
				EQ(VALUE("a"), VALUE("b")),
				EQ(VALUE("b"), VALUE("c")),
				EQ(VALUE("c"), VALUE("d")),
			),
			expected: &Expr{
				code: "(? = ?) OR (? = ?) OR (? = ?)",
				args: []interface{}{"a", "b", "b", "c", "c", "d"},
			},
		},

		{
			name: "OR: list values must be joined without NULL",
			expr: OR(
				EQ(VALUE("a"), VALUE("b")),
				nil,
				EQ(VALUE("c"), VALUE("d")),
			),
			expected: &Expr{
				code: "(? = ?) OR (? = ?)",
				args: []interface{}{"a", "b", "c", "d"},
			},
		},

		// NOT
		{
			name: "NOT: value must be negated",
			expr: NOT(EQ(VALUE("a"), VALUE("b"))),
			expected: &Expr{
				code: "NOT ? = ?",
				args: []interface{}{"a", "b"},
			},
		},

		{
			name:     "NOT: zero value must be skipped",
			expr:     NOT(nil),
			expected: nil,
		},

		// FALSE
		{
			name:     "FALSE: must return expression",
			expr:     FALSE(EXPRESSION("a")),
			expected: &Expr{code: "a = 0", args: nil},
		},
		{
			name:     "FALSE: must return nil if zero value",
			expr:     FALSE(nil),
			expected: nil,
		},

		// TRUE
		{
			name:     "TRUE: must return expression",
			expr:     TRUE(EXPRESSION("a")),
			expected: &Expr{code: "a = 1", args: nil},
		},
		{
			name:     "TRUE: must return nil if zero value",
			expr:     TRUE(nil),
			expected: nil,
		},

		// ALWAYS
		{
			name:     "ALWAYS: must return expression",
			expr:     ALWAYS(),
			expected: &Expr{code: "1", args: nil},
		},

		// EQ
		{
			name: "EQ: must return expression",
			expr: EQ(EXPRESSION("a"), VALUE("b")),
			expected: &Expr{
				code: "a = ?",
				args: []interface{}{"b"},
			},
		},
		{
			name:     "EQ: must return nil if zero value in first argument",
			expr:     EQ(EXPRESSION("a"), nil),
			expected: nil,
		},
		{
			name:     "EQ: must return nil if zero value in second argument",
			expr:     EQ(nil, VALUE("b")),
			expected: nil,
		},

		// LT
		{
			name: "LT: must return expression",
			expr: LT(EXPRESSION("a"), VALUE("b")),
			expected: &Expr{
				code: "a < ?",
				args: []interface{}{"b"},
			},
		},
		{
			name:     "LT: must return nil if zero value in first argument",
			expr:     LT(EXPRESSION("a"), nil),
			expected: nil,
		},
		{
			name:     "LT: must return nil if zero value in second argument",
			expr:     LT(nil, VALUE("b")),
			expected: nil,
		},

		// LE
		{
			name: "LE: must return expression",
			expr: LE(EXPRESSION("a"), VALUE("b")),
			expected: &Expr{
				code: "a <= ?",
				args: []interface{}{"b"},
			},
		},
		{
			name:     "LE: must return nil if zero value in first argument",
			expr:     LE(EXPRESSION("a"), nil),
			expected: nil,
		},
		{
			name:     "LE: must return nil if zero value in second argument",
			expr:     LE(nil, VALUE("b")),
			expected: nil,
		},

		// GT
		{
			name: "GT: must return expression",
			expr: GT(EXPRESSION("a"), VALUE("b")),
			expected: &Expr{
				code: "a > ?",
				args: []interface{}{"b"},
			},
		},
		{
			name:     "GT: must return nil if zero value in first argument",
			expr:     GT(EXPRESSION("a"), nil),
			expected: nil,
		},
		{
			name:     "LT: must return nil if zero value in second argument",
			expr:     GT(nil, VALUE("b")),
			expected: nil,
		},

		// GE
		{
			name: "GE: must return expression",
			expr: GE(EXPRESSION("a"), VALUE("b")),
			expected: &Expr{
				code: "a >= ?",
				args: []interface{}{"b"},
			},
		},
		{
			name:     "GE: must return nil if zero value in first argument",
			expr:     GE(EXPRESSION("a"), nil),
			expected: nil,
		},
		{
			name:     "GE: must return nil if zero value in second argument",
			expr:     GE(nil, VALUE("b")),
			expected: nil,
		},

		// LIKE
		{
			name: "LIKE: must return expression",
			expr: LIKE(EXPRESSION("a"), VALUE("b")),
			expected: &Expr{
				code: "a LIKE ?",
				args: []interface{}{"b"},
			},
		},
		{
			name:     "LIKE: must return nil if zero value in first argument",
			expr:     LIKE(EXPRESSION("a"), nil),
			expected: nil,
		},
		{
			name:     "LIKE: must return nil if zero value in second argument",
			expr:     LIKE(nil, VALUE("b")),
			expected: nil,
		},

		// IN
		{
			name: "IN: must return expression",
			expr: IN(EXPRESSION("a"), VALUES("b", "c")),
			expected: &Expr{
				code: "a IN (?, ?)",
				args: []interface{}{"b", "c"},
			},
		},

		// BETWEEN
		{
			name: "BETWEEN: must return expression",
			expr: BETWEEN(EXPRESSION("a"), VALUE("b"), VALUE("c")),
			expected: &Expr{
				code: "(a BETWEEN ? AND ?)",
				args: []interface{}{"b", "c"},
			},
		},
		{
			name:     "BETWEEN: must return nil if zero value in first argument",
			expr:     BETWEEN(EXPRESSION("a"), nil, VALUE("c")),
			expected: nil,
		},
		{
			name:     "BETWEEN: must return nil if zero value in second argument",
			expr:     BETWEEN(EXPRESSION("a"), VALUE("b"), nil),
			expected: nil,
		},
		{
			name:     "BETWEEN: must return nil if zero value in primary argument",
			expr:     BETWEEN(nil, VALUE("b"), VALUE("c")),
			expected: nil,
		},

		// IF
		{
			name: "IF: true must return first expression",
			expr: IF(true, VALUE("b"), VALUE("c")),
			expected: &Expr{
				code: "?",
				args: []interface{}{"b"},
			},
		},
		{
			name: "IF: false must return second expression",
			expr: IF(false, VALUE("b"), VALUE("c")),
			expected: &Expr{
				code: "?",
				args: []interface{}{"c"},
			},
		},

		// ISNULL
		{
			name: "ISNULL: must return expression",
			expr: ISNULL(EXPRESSION("a")),
			expected: &Expr{
				code: "a IS NULL",
			},
		},
		{
			name:     "ISNULL: must return nil if zero value",
			expr:     ISNULL(nil),
			expected: nil,
		},

		// ISNOTNULL
		{
			name: "ISNOTNULL: must return expression",
			expr: ISNOTNULL(EXPRESSION("a")),
			expected: &Expr{
				code: "a IS NOT NULL",
			},
		},
		{
			name:     "ISNOTNULL: must return nil if zero value",
			expr:     ISNOTNULL(nil),
			expected: nil,
		},

		// OPTIONAL
		{
			name:     "OPTIONAL: list values must return first of them",
			expr:     OPTIONAL("a", "b"),
			expected: &Expr{code: "?", args: []interface{}{"a"}},
		},
		{
			name:     "OPTIONAL: list values with first zero must skip it",
			expr:     OPTIONAL("", "b"),
			expected: &Expr{code: "?", args: []interface{}{"b"}},
		},
		{
			name:     "OPTIONAL: list empty values must return nil",
			expr:     OPTIONAL("", ""),
			expected: nil,
		},

		// COALESCE
		{
			name:     "COALESCE: list values must return first of them",
			expr:     COALESCE("a", "b"),
			expected: &Expr{code: "?", args: []interface{}{"a"}},
		},
		{
			name:     "COALESCE: list values with first zero must return it",
			expr:     COALESCE("", "b"),
			expected: &Expr{code: "?", args: []interface{}{""}},
		},
		{
			name:     "COALESCE: list values with first nil must skip it",
			expr:     COALESCE(nil, "b"),
			expected: &Expr{code: "?", args: []interface{}{"b"}},
		},
		{
			name:     "COALESCE: list empty values must return nil",
			expr:     COALESCE(nil, nil),
			expected: nil,
		},

		// NULLABLE
		{
			name:     "NULLABLE: null value must be skipped",
			expr:     NULLABLE(NULL),
			expected: nil,
		},
		{
			name:     "NULLABLE: non-null value must be returned",
			expr:     NULLABLE("a"),
			expected: &Expr{code: "?", args: []interface{}{"a"}},
		},
		{
			name:     "NULLABLE: zero value must be returned as NULL",
			expr:     NULLABLE(""),
			expected: &Expr{code: "?", args: []interface{}{nil}},
		},

		// CASE
		{
			name: "CASE: must return expression",
			expr: CASE(
				EXPRESSION("def"),
				VALUE("b"),
				VALUE("c"),
			),
			expected: &Expr{
				code: "CASE ? ? ELSE def END",
				args: []interface{}{"b", "c"},
			},
		},

		// WHEN
		{
			name: "WHEN: must return expression",
			expr: WHEN(
				EQ(VALUE("a"), VALUE("b")),
				VALUE("c"),
			),
			expected: &Expr{
				code: "WHEN ? = ? THEN ?",
				args: []interface{}{"a", "b", "c"},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var actual *Expr
			if !isNil(test.expr) {
				actual = test.expr.Build()
			}
			assert.Equal(t, test.expected, actual)
		})
	}
}
