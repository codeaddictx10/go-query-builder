package main

import (
	"fmt"
	"log"
	"net/url"

	qb "github.com/codeaddictx10/query-builder"
)

// usersQuery uses cursor-based pagination (default).
// Supported query parameters:
//
//	?cursor=<token>      opaque cursor from a previous response
//	?per_page=N          page size (default 20); actual LIMIT = N+1
//	?include=posts,companies
//	?filter[name]=alice
//	?filter[email]=@example
//	?filter[company_name]=acme
//	?filter[post_title]=hello
//	?filter[verified]=true
//	?sort=name,-created_at,posts.published_at,companies.name
func usersQuery(params url.Values, format qb.PlaceholderFormat) (string, []any, error) {
	perPage := intParam(params, "per_page", 20)

	return qb.For("users", params).
		WithPlaceholderFormat(format).
		AllowedIncludes(
			qb.Include("posts", "posts",
				"LEFT JOIN posts ON posts.user_id = users.id"),
			qb.Include("companies", "companies",
				"LEFT JOIN companies ON companies.id = users.company_id"),
		).
		AllowedFilters(
			qb.Exact("name"),
			qb.PartialOn("email", "users.email"),
			qb.ExactOn("company_name", "companies.name"),
			qb.PartialOn("post_title", "posts.title"),
			qb.Scope("verified", func(b *qb.QueryBuilder, val string) {
				if val == "true" {
					b.AddRawCondition("users.email_verified_at IS NOT NULL")
				} else {
					b.AddRawCondition("users.email_verified_at IS NULL")
				}
			}),
		).
		AllowedSorts(
			qb.Sort("name"),
			qb.SortOn("created_at", "users.created_at"),
			qb.SortOn("posts.published_at", "posts.published_at"),
			qb.SortOn("companies.name", "companies.name"),
		).
		CursorPaginate("users.id", perPage).
		Build("users.*")
}

// usersQueryOffset uses traditional offset pagination.
// Supported query parameters: same filters/sorts as usersQuery, plus ?page=N.
func usersQueryOffset(params url.Values, format qb.PlaceholderFormat) (string, []any, error) {
	page := intParam(params, "page", 1)
	perPage := intParam(params, "per_page", 20)

	return qb.For("users", params).
		WithPlaceholderFormat(format).
		AllowedIncludes(
			qb.Include("posts", "posts",
				"LEFT JOIN posts ON posts.user_id = users.id"),
			qb.Include("companies", "companies",
				"LEFT JOIN companies ON companies.id = users.company_id"),
		).
		AllowedFilters(
			qb.Exact("name"),
			qb.PartialOn("email", "users.email"),
			qb.ExactOn("company_name", "companies.name"),
		).
		AllowedSorts(
			qb.Sort("name"),
			qb.SortOn("created_at", "users.created_at"),
		).
		Paginate(page, perPage).
		Build("users.*")
}

func main() {
	// Simulate a cursor from a previous response (last seen id = 100).
	nextCursor := qb.EncodeCursor(100)

	cursorScenarios := []struct {
		label  string
		params url.Values
		format qb.PlaceholderFormat
	}{
		// --- Cursor pagination (default) ---
		{
			label:  "[cursor/postgres] first page — no cursor, auto ORDER BY id ASC",
			params: url.Values{"per_page": {"10"}},
			format: qb.Dollar,
		},
		{
			label:  "[cursor/postgres] second page — cursor advances the window",
			params: url.Values{"cursor": {nextCursor}, "per_page": {"10"}},
			format: qb.Dollar,
		},
		{
			label: "[cursor/postgres] with filter + explicit sort (no auto ORDER BY)",
			params: url.Values{
				"cursor":         {nextCursor},
				"filter[name]":   {"alice"},
				"sort":           {"name"},
				"per_page":       {"10"},
			},
			format: qb.Dollar,
		},
		{
			label: "[cursor/postgres] include posts + cursor",
			params: url.Values{
				"cursor":             {nextCursor},
				"include":            {"posts"},
				"filter[post_title]": {"hello"},
				"per_page":           {"5"},
			},
			format: qb.Dollar,
		},
		{
			label: "[cursor/mysql] cursor pagination with Question placeholders",
			params: url.Values{
				"cursor":   {nextCursor},
				"per_page": {"20"},
			},
			format: qb.Question,
		},
		{
			label: "[cursor/sqlserver] cursor pagination with AtP placeholders",
			params: url.Values{
				"cursor":   {nextCursor},
				"per_page": {"20"},
			},
			format: qb.AtP,
		},
	}

	fmt.Println("=== Cursor pagination (default) ===")
	for _, s := range cursorScenarios {
		sql, args, err := usersQuery(s.params, s.format)
		if err != nil {
			log.Fatalf("scenario %q: %v", s.label, err)
		}
		fmt.Printf("==> %s\n    SQL:  %s\n    args: %v\n\n", s.label, sql, args)
	}

	// Demonstrate NextCursorPage usage.
	fmt.Println("=== NextCursorPage helper ===")
	resultsReturned := 21 // query fetched perPage+1=21 rows
	perPage := 20
	lastID := 120
	page := qb.NextCursorPage(resultsReturned, perPage, lastID)
	fmt.Printf("HasNext: %v\nNextCursor token: %s\nDecoded: %s\n\n",
		page.HasNext, page.NextCursor, qb.DecodeCursor(page.NextCursor))

	offsetScenarios := []struct {
		label  string
		params url.Values
		format qb.PlaceholderFormat
	}{
		// --- Offset pagination (explicit opt-in) ---
		{
			label:  "[offset/postgres] page 1",
			params: url.Values{"page": {"1"}, "per_page": {"10"}},
			format: qb.Dollar,
		},
		{
			label:  "[offset/postgres] page 3 with filter + sort",
			params: url.Values{"filter[name]": {"bob"}, "sort": {"-created_at"}, "page": {"3"}, "per_page": {"25"}},
			format: qb.Dollar,
		},
		{
			label: "[offset/oracle] page 2",
			params: url.Values{
				"filter[company_name]": {"acme"},
				"sort":                 {"name"},
				"page":                 {"2"},
				"per_page":             {"15"},
			},
			format: qb.Colon,
		},
	}

	fmt.Println("=== Offset pagination (opt-in) ===")
	for _, s := range offsetScenarios {
		sql, args, err := usersQueryOffset(s.params, s.format)
		if err != nil {
			log.Fatalf("scenario %q: %v", s.label, err)
		}
		fmt.Printf("==> %s\n    SQL:  %s\n    args: %v\n\n", s.label, sql, args)
	}
}

// intParam reads an integer query param with a fallback default.
func intParam(params url.Values, key string, def int) int {
	raw := params.Get(key)
	if raw == "" {
		return def
	}
	var n int
	if _, err := fmt.Sscanf(raw, "%d", &n); err != nil || n < 1 {
		return def
	}
	return n
}
