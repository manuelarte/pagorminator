package cursorpagination

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/manuelarte/pagorminator/internal"
	"github.com/manuelarte/pagorminator/pageshared"
)

// ModifyStatement Modify the query clause to apply cursor pagination.
func (p *Pagination) ModifyStatement(stm *gorm.Statement) {
	tx := stm.DB
	tx.Set(pageshared.PagorminatorClause, p)

	if p.hasCursorValues() {
		cursorWhereClause := internal.NewCursorWhereExpression(p.buildCursorWhere())
		tx.Set(pageshared.PagorminatorCursorWhereClause, cursorWhereClause)
		tx = tx.Where(cursorWhereClause)
	}

	if len(p.cursors) > 0 {
		sort := make(pageshared.Sort, len(p.cursors))
		for i, cursor := range p.cursors {
			sort[i] = cursor.Order()
		}

		tx.Clauses(sort.GormClause())
	}

	if p.size > 0 {
		tx.Limit(p.size)
	}
}

// Build N/A for pagination.
func (p *Pagination) Build(_ clause.Builder) {
	// method needed to implement interface [clause.Expression]
}

func (p *Pagination) buildCursorWhere() clause.Expression {
	conditions := make([]clause.Expression, len(p.cursors))
	for i := range p.cursors {
		andConditions := make([]clause.Expression, 0, i+1)
		for j := range i {
			andConditions = append(andConditions, clause.Eq{
				Column: pageshared.GormColumn(p.cursors[j].Column()),
				Value:  p.cursors[j].value,
			})
		}

		column := pageshared.GormColumn(p.cursors[i].Column())
		switch p.cursors[i].order.(type) {
		case pageshared.Asc:
			andConditions = append(andConditions, clause.Gt{
				Column: column,
				Value:  p.cursors[i].value,
			})
		case pageshared.Desc:
			andConditions = append(andConditions, clause.Lt{
				Column: column,
				Value:  p.cursors[i].value,
			})
		}

		if len(andConditions) == 1 {
			conditions[i] = andConditions[0]
		} else {
			conditions[i] = clause.AndConditions{Exprs: andConditions}
		}
	}

	if len(conditions) == 1 {
		return conditions[0]
	}

	return clause.OrConditions{Exprs: conditions}
}

func (p *Pagination) hasCursorValues() bool {
	return len(p.cursors) > 0 && p.cursors[0].value != nil
}
