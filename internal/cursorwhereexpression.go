package internal

import "gorm.io/gorm/clause"

var _ clause.Expression = new(CursorWhereExpression)

// CursorWhereExpression marks the cursor condition so count queries can remove it.
type CursorWhereExpression struct {
	expression clause.Expression
}

// NewCursorWhereExpression wraps a condition as a cursor pagination condition.
func NewCursorWhereExpression(expression clause.Expression) CursorWhereExpression {
	return CursorWhereExpression{expression: expression}
}

// Build writes the wrapped condition to the SQL builder.
func (e CursorWhereExpression) Build(builder clause.Builder) {
	e.expression.Build(builder)
}
