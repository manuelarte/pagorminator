package pageshared

const (
	// PagorminatorClause is the key used to store the pagination clause in the GORM statement context.
	PagorminatorClause = "pagorminator:clause"
	// PagorminatorCursorWhereClause stores the cursor pagination condition to strip from count queries.
	PagorminatorCursorWhereClause = "pagorminator:cursor:where:clause"
)
