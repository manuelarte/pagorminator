package pageshared

import "gorm.io/gorm/clause"

const (
	// PagorminatorClause is the key used to store the pagination clause in the GORM statement context.
	PagorminatorClause = "pagorminator:clause"
	// PagorminatorCursorWhereClause stores the cursor pagination condition to strip from count queries.
	PagorminatorCursorWhereClause = "pagorminator:cursor:where:clause"
)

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
