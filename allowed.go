package querybuilder

// AllowedFilter pairs a query param name with a SQL field and filter strategy.
type AllowedFilter struct {
	param    string
	field    string
	strategy Filter
}

// AllowedSort pairs a query param name with the SQL field to sort on.
type AllowedSort struct {
	param string
	field string
}

// AllowedInclude describes a JOIN that can be requested via ?include= or
// auto-resolved when a filter/sort references its alias in dot-notation.
type AllowedInclude struct {
	param   string // name used in ?include=
	alias   string // table alias; must match the prefix in dot-notation fields
	joinSQL string // full JOIN clause, e.g. "LEFT JOIN posts ON posts.user_id = users.id"
}

// Exact matches filter[param]=val as: param = $N
func Exact(param string) AllowedFilter {
	return AllowedFilter{param: param, field: param, strategy: ExactFilter{}}
}

// Partial matches filter[param]=val as: param ILIKE $N
func Partial(param string) AllowedFilter {
	return AllowedFilter{param: param, field: param, strategy: PartialFilter{}}
}

// ExactOn matches filter[param]=val against an explicit SQL field.
func ExactOn(param, field string) AllowedFilter {
	return AllowedFilter{param: param, field: field, strategy: ExactFilter{}}
}

// PartialOn matches filter[param]=val against an explicit SQL field via ILIKE.
func PartialOn(param, field string) AllowedFilter {
	return AllowedFilter{param: param, field: field, strategy: PartialFilter{}}
}

// Scope matches filter[param]=val and delegates condition building to fn.
func Scope(param string, fn func(qb *QueryBuilder, value string)) AllowedFilter {
	return AllowedFilter{param: param, field: "", strategy: ScopeFilter{Fn: fn}}
}

// Sort allows ?sort=param or ?sort=-param on the column matching param.
func Sort(param string) AllowedSort {
	return AllowedSort{param: param, field: param}
}

// SortOn allows ?sort=param or ?sort=-param on an explicit SQL field.
func SortOn(param, field string) AllowedSort {
	return AllowedSort{param: param, field: field}
}

// Include registers a JOIN available via ?include=param or auto-resolved
// when a filter/sort field starts with alias followed by a dot.
func Include(param, alias, joinSQL string) AllowedInclude {
	return AllowedInclude{param: param, alias: alias, joinSQL: joinSQL}
}
