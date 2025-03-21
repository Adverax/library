package query

import (
	"github.com/adverax/library/exprs"
	"testing"
)

func TestRequest_Build(t *testing.T) {
	type Test struct {
		name string
		req  *SelectRequest
		sql  string
		args []interface{}
	}

	tests := []Test{
		{
			name: "empty",
			req:  NewSelect(),
		},
		{
			name: "add",
			req: NewSelect().
				Select(FIELD("table1.*")).
				Select(FIELD("table2.*")).
				Select(
					SUBQUERY(
						NewSelect().
							Select(FIELD("table3.*")).
							From(TABLE("table3")).
							Where(exprs.EQ(FIELD("table3.id"), exprs.VALUE(0))),
					).WithAlias("alias"),
				).
				From(
					DATASETS(TABLE("table1")).
						InnerJoin(TABLE("table2").
							On(
								exprs.EQ(
									FIELD("table1.id"),
									FIELD("table2.id"),
								),
							))).
				Where(exprs.EQ(FIELD("table1.id"), exprs.VALUE(1))).
				Where(
					exprs.OR(
						exprs.EQ(FIELD("table2.id"), exprs.VALUE(2)),
						exprs.EQ(FIELD("table2.id"), exprs.VALUE(3)),
					),
				).
				Where(exprs.EQ(FIELD("table2.id"), exprs.VALUE(4))).
				Group("table1.id").
				Order(exprs.ASC("table1.a")).
				Order(exprs.DESC("table1.b")).
				Offset(20).
				Limit(10),
			sql: `SELECT
  table1.*,
  table2.*,
  (SELECT
  table3.*
FROM
 table3
WHERE
  (table3.id = ?)) AS alias
FROM
 table1
INNER JOIN table2 ON table1.id = table2.id
WHERE
  (table1.id = ?) AND
  ((table2.id = ?) OR (table2.id = ?)) AND
  (table2.id = ?)
GROUP BY
  table1.id
ORDER BY
  table1.a, table1.b DESC
OFFSET 20
LIMIT 10`,
			args: []interface{}{0, 1, 2, 3, 4},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := test.req.Build()
			if request.Code() != test.sql {
				t.Errorf("sql: %s != %s", request.Code(), test.sql)
			}
			if len(request.Args()) != len(test.args) {
				t.Errorf("args: %d != %d", len(request.Args()), len(test.args))
			}
			for i, arg := range request.Args() {
				if arg != test.args[i] {
					t.Errorf("arg[%d]: %v != %v", i, arg, test.args[i])
				}
			}
		})
	}
}
