// Package querybuilder provides a fluent, deny-by-default SQL query builder
// designed for use with database/sql. It translates HTTP query parameters
// (filters, sorts, includes, pagination) into a parameterised (string, []any)
// pair ready for db.QueryContext — with no ORM and no reflection.
//
// # Quick start
//
//	sql, args, err := querybuilder.For("users", r.URL.Query()).
//	    AllowedIncludes(
//	        querybuilder.Include("posts", "posts",
//	            "LEFT JOIN posts ON posts.user_id = users.id"),
//	    ).
//	    AllowedFilters(
//	        querybuilder.Exact("name"),
//	        querybuilder.PartialOn("email", "users.email"),
//	    ).
//	    AllowedSorts(
//	        querybuilder.Sort("name"),
//	        querybuilder.SortOn("created_at", "users.created_at"),
//	    ).
//	    Paginate(page, perPage).
//	    Build("users.*")
//
// # Deny-by-default
//
// Only parameters explicitly registered with AllowedFilters, AllowedSorts, and
// AllowedIncludes have any effect. Unrecognised query parameters are silently
// dropped, so clients cannot inject arbitrary SQL through query params.
//
// # Placeholder formats
//
// The default placeholder style is Dollar ($1, $2 …) for PostgreSQL.
// Override with WithPlaceholderFormat for other databases:
//
//	querybuilder.For("users", params).WithPlaceholderFormat(querybuilder.Question) // MySQL
//	querybuilder.For("users", params).WithPlaceholderFormat(querybuilder.AtP)      // SQL Server
//	querybuilder.For("users", params).WithPlaceholderFormat(querybuilder.Colon)    // Oracle
//
// PartialFilter automatically uses ILIKE for Dollar (PostgreSQL) and LIKE for
// all other formats.
//
// # OR conditions
//
// Use AddOrGroup inside a Scope filter (or directly in the chain) to group
// conditions under OR:
//
//	querybuilder.Scope("search", func(b *querybuilder.QueryBuilder, val string) {
//	    b.AddOrGroup(
//	        querybuilder.Cond{SQL: "name ILIKE ?",  Arg: "%" + val + "%"},
//	        querybuilder.Cond{SQL: "email ILIKE ?", Arg: "%" + val + "%"},
//	    )
//	})
//
// # GROUP BY and HAVING
//
//	querybuilder.For("orders", params).
//	    GroupBy("status").
//	    Having("COUNT(*) > ?", 5).
//	    Build("status, COUNT(*) AS total")
//
// # Security
//
// The table argument to For() and the columns argument to Build() are
// validated against a strict identifier allowlist and will return an error
// if they contain quotes, semicolons, or other unsafe characters. Both must
// be hard-coded literals — never user-supplied values.
//
// AddRawCondition appends a SQL fragment verbatim. It is intended for static
// predicates only (e.g. "deleted_at IS NULL"). Never pass user-controlled
// input to it; use a Scope filter with bound args instead.
package querybuilder
