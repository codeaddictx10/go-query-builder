package querybuilder

import "strings"

// Cond is a single bound condition intended for use with AddOrGroup.
// SQL must contain exactly one "?" as a placeholder token; the builder
// replaces it with the format-appropriate placeholder at call time.
//
//	b.AddOrGroup(
//	    qb.Cond{SQL: "name ILIKE ?", Arg: "%" + val + "%"},
//	    qb.Cond{SQL: "email ILIKE ?", Arg: "%" + val + "%"},
//	)
type Cond struct {
	SQL string
	Arg any
}

// AddOrGroup appends a parenthesized OR group to the WHERE clause:
//
//	(name ILIKE $1 OR email ILIKE $2)
//
// Each Cond.SQL must contain exactly one "?" placeholder token.
// Placeholder numbering continues from the current arg count, so
// AddOrGroup composes correctly with AllowedFilters and other conditions
// regardless of call order.
//
// Intended for use both directly in the builder chain and inside Scope
// filter functions.
func (qb *QueryBuilder) AddOrGroup(conds ...Cond) *QueryBuilder {
	if len(conds) == 0 {
		return qb
	}
	parts := make([]string, 0, len(conds))
	for _, c := range conds {
		ph := qb.nextPlaceholder()
		qb.args = append(qb.args, c.Arg)
		parts = append(parts, strings.Replace(c.SQL, "?", ph, 1))
	}
	qb.conditions = append(qb.conditions, "("+strings.Join(parts, " OR ")+")")
	return qb
}
