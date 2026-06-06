package querybuilder

import "fmt"

// Filter is the strategy interface applied per allowed filter param.
type Filter interface {
	Apply(qb *QueryBuilder, value, field string)
}

// ExactFilter emits: field = $N
type ExactFilter struct{}

func (f ExactFilter) Apply(qb *QueryBuilder, value, field string) {
	placeholder := qb.nextPlaceholder()
	qb.addCondition(fmt.Sprintf("%s = %s", field, placeholder), value)
}

// PartialFilter emits a case-insensitive LIKE condition.
// PostgreSQL (Dollar format) uses ILIKE; all other dialects use LIKE.
// The value is automatically wrapped in %…%.
type PartialFilter struct{}

func (f PartialFilter) Apply(qb *QueryBuilder, value, field string) {
	placeholder := qb.nextPlaceholder()
	qb.addCondition(fmt.Sprintf("%s %s %s", field, qb.placeholder.LikeOp(), placeholder), "%"+value+"%")
}

// ScopeFilter delegates to an arbitrary function, enabling custom conditions.
type ScopeFilter struct {
	Fn func(qb *QueryBuilder, value string)
}

func (f ScopeFilter) Apply(qb *QueryBuilder, value, _ string) {
	f.Fn(qb, value)
}
