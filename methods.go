package querybuilder

import (
	"net/url"
	"strings"
)

// AllowedIncludes registers valid JOINs. Those named in ?include= are applied
// at Build time; all are available for auto-resolution via dot-notation fields.
// May be called in any order relative to AllowedFilters and AllowedSorts.
func (qb *QueryBuilder) AllowedIncludes(includes ...AllowedInclude) *QueryBuilder {
	qb.allowedIncludes = append(qb.allowedIncludes, includes...)
	requested := qb.parseIncludeParam(qb.params)
	for _, inc := range includes {
		if requested[inc.param] {
			qb.requestedIncludes[inc.param] = true
		}
	}
	return qb
}

// AllowedFilters parses filter[param]=val pairs and queues matching strategies.
// Conditions and any required JOINs are applied at Build time, so this may be
// called before or after AllowedIncludes.
func (qb *QueryBuilder) AllowedFilters(filters ...AllowedFilter) *QueryBuilder {
	active := qb.parseFilterParams(qb.params)
	for _, f := range filters {
		val, ok := active[f.param]
		if !ok {
			continue
		}
		qb.pendingFilters = append(qb.pendingFilters, pendingFilter{f, val})
	}
	return qb
}

// AllowedSorts parses ?sort=field,-other and queues allowed orderings.
// A leading "-" signals DESC; no prefix means ASC. Applied at Build time.
func (qb *QueryBuilder) AllowedSorts(sorts ...AllowedSort) *QueryBuilder {
	sortParam := qb.params.Get("sort")
	if sortParam == "" {
		return qb
	}
	allowedMap := make(map[string]AllowedSort, len(sorts))
	for _, s := range sorts {
		allowedMap[s.param] = s
	}
	for _, part := range strings.Split(sortParam, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		dir := "ASC"
		name := part
		if strings.HasPrefix(part, "-") {
			dir = "DESC"
			name = part[1:]
		}
		s, ok := allowedMap[name]
		if !ok {
			continue
		}
		qb.pendingSorts = append(qb.pendingSorts, pendingSort{s.field, dir})
	}
	return qb
}

// GroupBy adds columns to the GROUP BY clause.
// Each column must be a valid SQL identifier or dot-notation field (e.g. "status", "posts.category").
func (qb *QueryBuilder) GroupBy(cols ...string) *QueryBuilder {
	qb.groupByCols = append(qb.groupByCols, cols...)
	return qb
}

// Having adds a condition to the HAVING clause.
// Use "?" as the placeholder token for each bound argument.
// Multiple Having calls are joined with AND.
//
//	.GroupBy("status").
//	.Having("COUNT(*) > ?", 5)
func (qb *QueryBuilder) Having(clause string, args ...any) *QueryBuilder {
	qb.pendingHavings = append(qb.pendingHavings, pendingHaving{clause, args})
	return qb
}

// Paginate sets LIMIT and OFFSET based on 1-indexed page and per-page size.
func (qb *QueryBuilder) Paginate(page, perPage int) *QueryBuilder {
	if page < 1 {
		page = 1
	}
	limit := perPage
	offset := (page - 1) * perPage
	qb.limitVal = &limit
	qb.offsetVal = &offset
	return qb
}

// parseFilterParams extracts filter[name]=value pairs from query params.
func (qb *QueryBuilder) parseFilterParams(params url.Values) map[string]string {
	result := make(map[string]string)
	for key, vals := range params {
		if strings.HasPrefix(key, "filter[") && strings.HasSuffix(key, "]") && len(vals) > 0 {
			name := key[7 : len(key)-1]
			result[name] = vals[0]
		}
	}
	return result
}

// parseIncludeParam splits the comma-separated ?include= value into a set.
func (qb *QueryBuilder) parseIncludeParam(params url.Values) map[string]bool {
	result := make(map[string]bool)
	raw := params.Get("include")
	if raw == "" {
		return result
	}
	for _, part := range strings.Split(raw, ",") {
		if p := strings.TrimSpace(part); p != "" {
			result[p] = true
		}
	}
	return result
}
