package querybuilder

import (
	"fmt"
	"net/url"
	"strings"
)

type pendingFilter struct {
	af    AllowedFilter
	value string
}

type pendingSort struct {
	field string
	dir   string
}

type pendingHaving struct {
	clause string
	args   []any
}

// QueryBuilder accumulates SQL fragments and renders them via Build.
// All Allowed* methods may be called in any order before Build.
type QueryBuilder struct {
	table             string
	params            url.Values
	conditions        []string
	args              []any
	joins             []string
	joinsSeen         map[string]bool
	allowedIncludes   []AllowedInclude
	requestedIncludes map[string]bool
	pendingFilters    []pendingFilter
	pendingSorts      []pendingSort
	groupByCols       []string
	pendingHavings    []pendingHaving
	limitVal          *int
	offsetVal         *int
	placeholder       PlaceholderFormat
	cursorCol         string
	cursorPerPage     int
}

// For creates a new QueryBuilder for the given table, bound to the request params.
// table must be a valid SQL identifier (e.g. "users" or "public.users").
// The default placeholder format is Dollar ($1, $2 …) for PostgreSQL.
func For(table string, params url.Values) *QueryBuilder {
	return &QueryBuilder{
		table:             table,
		params:            params,
		joinsSeen:         make(map[string]bool),
		requestedIncludes: make(map[string]bool),
		placeholder:       Dollar,
	}
}

func (qb *QueryBuilder) nextPlaceholder() string {
	return qb.placeholder.Placeholder(len(qb.args) + 1)
}

func (qb *QueryBuilder) addCondition(clause string, arg any) {
	qb.conditions = append(qb.conditions, clause)
	qb.args = append(qb.args, arg)
}

// AddRawCondition appends a predicate verbatim with no bound argument
// (e.g. "deleted_at IS NULL"). The caller is entirely responsible for
// SQL safety — never pass user-controlled input here. For dynamic values
// use a Scope filter with AddOrGroup or bound args instead.
func (qb *QueryBuilder) AddRawCondition(clause string) *QueryBuilder {
	qb.conditions = append(qb.conditions, clause)
	return qb
}

func (qb *QueryBuilder) addJoin(alias, joinSQL string) {
	if qb.joinsSeen[alias] {
		return
	}
	qb.joinsSeen[alias] = true
	qb.joins = append(qb.joins, joinSQL)
}

func (qb *QueryBuilder) resolveIncludeForField(field string) {
	dotIdx := strings.Index(field, ".")
	if dotIdx == -1 {
		return
	}
	prefix := field[:dotIdx]
	for _, inc := range qb.allowedIncludes {
		if inc.alias == prefix {
			qb.addJoin(inc.alias, inc.joinSQL)
			return
		}
	}
}

// Build validates the table and columns identifiers, then applies all queued
// includes, filters, sorts, GROUP BY, and HAVING clauses in the correct order
// before rendering the final SQL string. It should be called once at the end
// of the chain.
//
// columns is interpolated directly into the SELECT clause and must be a
// hard-coded literal (e.g. "users.*" or "id, name") — never a user-supplied value.
func (qb *QueryBuilder) Build(columns string) (string, []any, error) {
	if err := validateTable(qb.table); err != nil {
		return "", nil, err
	}
	if err := validateColumns(columns); err != nil {
		return "", nil, err
	}

	// Apply explicit ?include= joins first so resolveIncludeForField
	// can see them when processing filters and sorts below.
	for _, inc := range qb.allowedIncludes {
		if qb.requestedIncludes[inc.param] {
			qb.addJoin(inc.alias, inc.joinSQL)
		}
	}

	// Apply pending filters — may auto-add JOINs for dot-notation fields.
	for _, pf := range qb.pendingFilters {
		qb.resolveIncludeForField(pf.af.field)
		pf.af.strategy.Apply(qb, pf.value, pf.af.field)
	}

	// Cursor WHERE condition: col > decoded_cursor_value, only when ?cursor= is present.
	if qb.cursorCol != "" {
		if token := qb.params.Get("cursor"); token != "" {
			val := DecodeCursor(token)
			ph := qb.nextPlaceholder()
			qb.args = append(qb.args, val)
			qb.conditions = append(qb.conditions, qb.cursorCol+" > "+ph)
		}
	}

	// Render HAVING clauses, adding their args to qb.args now so that
	// placeholder positions follow naturally after the WHERE args.
	havingParts := make([]string, 0, len(qb.pendingHavings))
	for _, ph := range qb.pendingHavings {
		clause := ph.clause
		for _, arg := range ph.args {
			clause = strings.Replace(clause, "?", qb.placeholder.Placeholder(len(qb.args)+1), 1)
			qb.args = append(qb.args, arg)
		}
		havingParts = append(havingParts, clause)
	}

	// Apply pending sorts — may auto-add JOINs for dot-notation fields.
	orderClauses := make([]string, 0, len(qb.pendingSorts))
	for _, ps := range qb.pendingSorts {
		qb.resolveIncludeForField(ps.field)
		orderClauses = append(orderClauses, ps.field+" "+ps.dir)
	}

	// Cursor pagination: default ORDER BY when no explicit sorts are registered.
	if qb.cursorCol != "" && len(orderClauses) == 0 {
		orderClauses = append(orderClauses, qb.cursorCol+" ASC")
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "SELECT %s FROM %s", columns, qb.table)

	for _, join := range qb.joins {
		sb.WriteString(" ")
		sb.WriteString(join)
	}

	if len(qb.conditions) > 0 {
		sb.WriteString(" WHERE ")
		sb.WriteString(strings.Join(qb.conditions, " AND "))
	}

	if len(qb.groupByCols) > 0 {
		sb.WriteString(" GROUP BY ")
		sb.WriteString(strings.Join(qb.groupByCols, ", "))
	}

	if len(havingParts) > 0 {
		sb.WriteString(" HAVING ")
		sb.WriteString(strings.Join(havingParts, " AND "))
	}

	if len(orderClauses) > 0 {
		sb.WriteString(" ORDER BY ")
		sb.WriteString(strings.Join(orderClauses, ", "))
	}

	// Copy args so that appending LIMIT/OFFSET does not mutate qb.
	args := make([]any, len(qb.args))
	copy(args, qb.args)

	if qb.limitVal != nil {
		args = append(args, *qb.limitVal)
		fmt.Fprintf(&sb, " LIMIT %s", qb.placeholder.Placeholder(len(args)))
	}

	if qb.offsetVal != nil {
		args = append(args, *qb.offsetVal)
		fmt.Fprintf(&sb, " OFFSET %s", qb.placeholder.Placeholder(len(args)))
	}

	return sb.String(), args, nil
}
