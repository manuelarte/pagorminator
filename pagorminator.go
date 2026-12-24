package pagorminator

import (
	"fmt"
	"reflect"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/manuelarte/pagorminator/cursorpagination"
	"github.com/manuelarte/pagorminator/internal"
	"github.com/manuelarte/pagorminator/pageshared"
)

const (
	countKey = "pagorminator.count"
)

var _ gorm.Plugin = new(PaGorminator)

// PaGorminator Gorm plugin to add pagination information to your pagination query.
type PaGorminator struct {
	Debug bool
}

// Name returns the name of the plugin.
func (p PaGorminator) Name() string {
	return "pagorminator"
}

// Initialize initializes the plugin and registers the callback for counting total elements.
func (p PaGorminator) Initialize(db *gorm.DB) error {
	if err := db.Callback().Query().
		Before("gorm:query").Register("pagorminator:count", p.count); err != nil {
		return fmt.Errorf("failed to register count callback: %w", err)
	}

	if err := db.Callback().Query().
		Before("gorm:after_query").Register("pagorminator:cursor:next", p.cursorNext); err != nil {
		return fmt.Errorf("failed to register cursor callback: %w", err)
	}

	return nil
}

func (p PaGorminator) count(db *gorm.DB) {
	if db.Statement.Schema == nil && db.Statement.Table == "" {
		return
	}

	if pageable, ok := p.getPageRequest(db); ok && !pageable.IsTotalElementsSet() {
		tx := db.Session(&gorm.Session{Context: db.Statement.Context})
		if p.Debug {
			tx = tx.Debug()
		}

		delete(tx.Statement.Clauses, "LIMIT")
		delete(tx.Statement.Clauses, "OFFSET")
		p.removeCursorWhereClause(tx)

		var totalElements int64

		tx = tx.Set(countKey, true)
		tx.Count(&totalElements)

		if tx.Error != nil {
			_ = db.AddError(tx.Error)
			return
		}

		_ = pageable.SetTotalElements(totalElements)
	}
}

func (p PaGorminator) removeCursorWhereClause(tx *gorm.DB) {
	cursorWhereRaw, hasCursorWhere := tx.Get(pageshared.PagorminatorCursorWhereClause)
	if !hasCursorWhere {
		return
	}

	switch cursorWhereRaw.(type) {
	case internal.CursorWhereExpression, *internal.CursorWhereExpression:
	default:
		return
	}

	whereClause, hasWhere := tx.Statement.Clauses["WHERE"]
	if !hasWhere {
		return
	}

	where, ok := whereClause.Expression.(clause.Where)
	if !ok {
		return
	}

	filteredExpressions, removed := removeCursorWhereExpr(where.Exprs)
	if !removed {
		return
	}

	if len(filteredExpressions) == 0 {
		delete(tx.Statement.Clauses, "WHERE")
		return
	}

	where.Exprs = filteredExpressions
	whereClause.Expression = where
	tx.Statement.Clauses["WHERE"] = whereClause
}

type cursorWhereRemovalResult struct {
	removed bool
	keep    bool
}

func removeCursorWhereExpr(
	expressions []clause.Expression,
) ([]clause.Expression, bool) {
	filteredExpressions := make([]clause.Expression, 0, len(expressions))
	removedAny := false

	for _, expression := range expressions {
		filteredExpression, removeAndKeep := removeExpression(expression)
		if removeAndKeep.removed {
			removedAny = true
		}

		if removeAndKeep.keep {
			filteredExpressions = append(filteredExpressions, filteredExpression)
		}
	}

	return filteredExpressions, removedAny
}

func removeExpression(
	expression clause.Expression,
) (clause.Expression, cursorWhereRemovalResult) {
	switch expression.(type) {
	case internal.CursorWhereExpression, *internal.CursorWhereExpression:
		return nil, cursorWhereRemovalResult{removed: true, keep: false}
	}

	switch expressionTyped := expression.(type) {
	case clause.AndConditions:
		filteredExpressions, removed := removeCursorWhereExpr(expressionTyped.Exprs)
		if !removed {
			return expressionTyped, cursorWhereRemovalResult{keep: true}
		}

		if len(filteredExpressions) == 0 {
			return nil, cursorWhereRemovalResult{removed: true}
		}

		expressionTyped.Exprs = filteredExpressions

		return expressionTyped, cursorWhereRemovalResult{removed: true, keep: true}
	case clause.OrConditions:
		filteredExpressions, removed := removeCursorWhereExpr(expressionTyped.Exprs)
		if !removed {
			return expressionTyped, cursorWhereRemovalResult{keep: true}
		}

		if len(filteredExpressions) == 0 {
			return nil, cursorWhereRemovalResult{removed: true}
		}

		expressionTyped.Exprs = filteredExpressions

		return expressionTyped, cursorWhereRemovalResult{removed: true, keep: true}
	case clause.NotConditions:
		filteredExpressions, removed := removeCursorWhereExpr(expressionTyped.Exprs)
		if !removed {
			return expressionTyped, cursorWhereRemovalResult{keep: true}
		}

		if len(filteredExpressions) == 0 {
			return nil, cursorWhereRemovalResult{removed: true}
		}

		expressionTyped.Exprs = filteredExpressions

		return expressionTyped, cursorWhereRemovalResult{removed: true, keep: true}
	}

	return expression, cursorWhereRemovalResult{keep: true}
}

func (p PaGorminator) cursorNext(db *gorm.DB) {
	if db.Error != nil || db.Statement.Dest == nil || db.Statement.Schema == nil {
		return
	}

	pagination, hasPagination := p.getPageRequest(db)
	if !hasPagination {
		return
	}

	cursorPagination, ok := pagination.(*cursorpagination.Pagination)
	if !ok {
		return
	}

	schema := db.Statement.Schema
	dest := db.Statement.Dest
	destValue := reflect.ValueOf(dest)

	if destValue.Kind() == reflect.Pointer {
		destValue = destValue.Elem()
	} else {
		return
	}

	if destValue.Kind() != reflect.Slice {
		return
	}

	latestLen := destValue.Len()
	if latestLen == 0 {
		cursorPagination.SetLatestQueryValues(latestLen, nil)
		return
	}

	destValue = destValue.Index(latestLen - 1)
	if destValue.Kind() == reflect.Pointer {
		destValue = destValue.Elem()
	} else {
		return
	}

	latestValues := make(map[string]any, len(cursorPagination.Cursors()))
	for _, colName := range getCursorColumns(cursorPagination.Cursors()) {
		if field := schema.LookUpField(colName); field != nil {
			fieldValue, _ := field.ValueOf(db.Statement.Context, destValue)
			latestValues[colName] = fieldValue
		} else {
			return
		}
	}

	cursorPagination.SetLatestQueryValues(latestLen, latestValues)
}

func (p PaGorminator) getPageRequest(db *gorm.DB) (Pagination, bool) {
	value, hasPagorminatorClause := db.Get(pageshared.PagorminatorClause)
	if !hasPagorminatorClause {
		return nil, false
	}

	paginationClause, okP := value.(Pagination)
	if !okP {
		return nil, false
	}

	countValue, okCount := db.Get(countKey)
	if okCount {
		isCount, ok := countValue.(bool)
		if ok && isCount {
			return nil, false
		}
	}

	return paginationClause, true
}

func getCursorColumns(cursors []cursorpagination.Cursor) []string {
	columns := make([]string, len(cursors))
	for i, cursor := range cursors {
		columns[i] = cursor.Column()
	}

	return columns
}
