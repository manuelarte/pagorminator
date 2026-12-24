package pagepagination

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/manuelarte/pagorminator/pageshared"
)

// ModifyStatement Modify the query clause to apply pagination.
func (p *Pagination) ModifyStatement(stm *gorm.Statement) {
	tx := stm.DB
	tx.Set(pageshared.PagorminatorClause, p)

	if !p.IsUnPaged() {
		tx = tx.Limit(p.size).Offset(p.Offset())
	}

	if p.IsSort() {
		tx.Clauses(p.sort.GormClause())
	}
}

// Build N/A for pagination.
func (p *Pagination) Build(_ clause.Builder) {
	// method needed to implement interface [clause.Expression]
}
