# query-builder

Pure Go SQL query builder for PostgreSQL. No ORM, no reflection — just a thin layer that safely translates HTTP query params into a parameterised `(string, []any)` pair ready for `database/sql`.

## Install

```sh
go get github.com/codeaddictx10/query-builder
```

Requires Go 1.21+.

## Quick start

```go
import qb "github.com/codeaddictx10/query-builder"

func listUsers(w http.ResponseWriter, r *http.Request) {
    sql, args, err := qb.For("users", r.URL.Query()).
        AllowedIncludes(
            qb.Include("posts",     "posts",     "LEFT JOIN posts ON posts.user_id = users.id"),
            qb.Include("companies", "companies", "LEFT JOIN companies ON companies.id = users.company_id"),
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
    if err != nil { ... }

    rows, err := db.QueryContext(ctx, sql, args...)
}
```

`Allowed*` methods may be called in any order. `Build` executes everything.

## Filters

Clients send `filter[param]=value`. Only registered params are applied; all others are silently ignored.

| Constructor | SQL emitted |
|---|---|
| `Exact("name")` | `name = $N` |
| `Partial("name")` | `name ILIKE $N` (wraps value in `%…%`) |
| `ExactOn("q", "users.email")` | `users.email = $N` |
| `PartialOn("q", "users.email")` | `users.email ILIKE $N` |
| `Scope("active", fn)` | calls `fn(qb, value)` — emit anything |

```
GET /users?filter[name]=alice&filter[email]=example.com
```

## Sorts

Clients send `?sort=field` (ASC) or `?sort=-field` (DESC), comma-separated for multiple columns. Only registered params are applied.

```
GET /users?sort=name,-created_at
```

```go
AllowedSorts(
    qb.Sort("name"),                          // ?sort=name
    qb.SortOn("created_at", "users.created_at"), // ?sort=-created_at
)
```

## Includes

Clients send `?include=posts,companies` to request explicit JOINs. Additionally, any filter or sort whose field uses dot-notation (e.g. `posts.title`) automatically adds the matching JOIN — regardless of whether the client requested it.

```
GET /users?include=posts&filter[post_title]=hello
// posts JOIN is added once, not twice
```

```go
AllowedIncludes(
    qb.Include("posts", "posts", "LEFT JOIN posts ON posts.user_id = users.id"),
)
AllowedFilters(
    qb.ExactOn("post_title", "posts.title"), // auto-resolves the JOIN
)
```

The `alias` argument (second parameter of `Include`) must match the table prefix used in dot-notation fields.

## Pagination

### Cursor pagination (default)

Cursor pagination is the recommended mode for large or live datasets. It avoids expensive `OFFSET` scans and stays stable when rows are inserted or deleted between pages.

```go
// Handler
func listUsers(w http.ResponseWriter, r *http.Request) {
    perPage := 20
    sql, args, err := qb.For("users", r.URL.Query()).
        AllowedFilters(...).
        AllowedSorts(...).
        CursorPaginate("users.id", perPage).   // cursor column + page size
        Build("users.*")

    rows, _ := db.QueryContext(ctx, sql, args...)
    users := scanUsers(rows)   // up to perPage+1 rows

    // Detect next page and encode the cursor for the client.
    page := qb.NextCursorPage(len(users), perPage, users[min(len(users), perPage)-1].ID)
    if page.HasNext {
        users = users[:perPage]   // trim the sentinel row
    }
    // Return users + page.NextCursor in your JSON response.
}
```

**How it works:**

| Request | SQL effect |
|---|---|
| `GET /users?per_page=20` (first page) | `ORDER BY users.id ASC LIMIT 21` |
| `GET /users?cursor=<token>&per_page=20` | `WHERE users.id > 100 ORDER BY users.id ASC LIMIT 21` |

- `LIMIT` is always `perPage+1`. The extra row tells `NextCursorPage` whether another page exists, so no COUNT query is needed.
- `ORDER BY col ASC` is added automatically when no explicit sorts are registered. If you register `AllowedSorts`, the cursor column is not appended — ensure your sort is deterministic.
- The cursor token is `base64url(string(value))`. Integers, UUIDs, timestamps, and any other scalar all work.

**Cursor helpers:**

```go
// Encode any scalar to a URL-safe cursor token.
token := qb.EncodeCursor(lastRow.ID)          // e.g. "MTAw"
token  = qb.EncodeCursor(lastRow.CreatedAt)   // timestamp as string

// Decode back (used internally; rarely needed directly).
val := qb.DecodeCursor(token)  // "100"

// Determine pagination state after executing the query.
page := qb.NextCursorPage(len(results), perPage, lastRow.ID)
// page.HasNext    — trim results to perPage when true
// page.NextCursor — opaque token; send to client as "next_cursor"
```

### Offset pagination

Use `Paginate` when you need traditional `LIMIT / OFFSET` behaviour (e.g. for a UI that shows page numbers).

```go
Paginate(page, perPage) // page is 1-indexed; page < 1 is treated as 1
```

Appends `LIMIT $N OFFSET $M` after WHERE/ORDER BY. The placeholder indices follow naturally from any WHERE args.

`CursorPaginate` and `Paginate` are mutually exclusive — the last call wins.

## Scope filters

Use `Scope` for conditions that cannot be expressed as a simple equality or ILIKE:

```go
qb.Scope("verified", func(b *qb.QueryBuilder, val string) {
    if val == "true" {
        b.AddRawCondition("email_verified_at IS NOT NULL")
    }
})
```

## Placeholder formats

The default placeholder style is `$N` (PostgreSQL). Override it with `WithPlaceholderFormat` for other databases:

```go
// MySQL / SQLite
qb.For("users", params).WithPlaceholderFormat(qb.Question)

// SQL Server
qb.For("users", params).WithPlaceholderFormat(qb.AtP)

// Oracle
qb.For("users", params).WithPlaceholderFormat(qb.Colon)
```

| Var | Style | Database |
|---|---|---|
| `qb.Dollar` | `$1, $2, $3` | PostgreSQL (default) |
| `qb.Question` | `?, ?, ?` | MySQL, MariaDB, SQLite |
| `qb.AtP` | `@p1, @p2, @p3` | SQL Server |
| `qb.Colon` | `:1, :2, :3` | Oracle |

The format applies to every placeholder in the query — WHERE args, LIMIT, and OFFSET.

Implement `PlaceholderFormat` yourself for any dialect not listed:

```go
type PlaceholderFormat interface {
    Placeholder(pos int) string  // pos is 1-indexed
}
```

> **Note:** NoSQL databases (MongoDB, Redis, DynamoDB, etc.) are not supported — this package generates SQL strings that have no meaning outside a relational database.

## Security

### `table` and `columns` must be hard-coded literals

`For(table, ...)` and `Build(columns)` validate their inputs against a strict allowlist of identifier characters. Both will return an error if the value contains quotes, semicolons, dashes, or other characters outside `[a-zA-Z0-9_.*,() ]`. **Never pass user-supplied strings to either argument.**

### `AddRawCondition` is the caller's responsibility

`AddRawCondition(clause)` appends a SQL fragment verbatim with no bound argument. It is intended for static predicates like `"deleted_at IS NULL"`. **Never pass user-controlled input here.** Use a `Scope` filter with a bound `$N` placeholder for any dynamic value.

### Filter/sort/include params are deny-by-default

Only params explicitly registered with `AllowedFilters`, `AllowedSorts`, and `AllowedIncludes` have any effect. Unrecognised params are silently dropped, so clients cannot inject arbitrary SQL through query parameters.

## API reference

```go
// Entry point
qb.For(table string, params url.Values) *QueryBuilder

// Configuration (any order)
.WithPlaceholderFormat(qb.PlaceholderFormat) *QueryBuilder  // default: qb.Dollar
.AllowedIncludes(...AllowedInclude)          *QueryBuilder
.AllowedFilters(...AllowedFilter)            *QueryBuilder
.AllowedSorts(...AllowedSort)               *QueryBuilder
.CursorPaginate(col string, perPage int)    *QueryBuilder   // cursor pagination (default)
.Paginate(page, perPage int)                *QueryBuilder   // offset pagination
.AddRawCondition(clause string)             *QueryBuilder   // see security note above

// Terminal
.Build(columns string) (string, []any, error)

// Cursor helpers
qb.EncodeCursor(val any) string
qb.DecodeCursor(token string) string
qb.NextCursorPage(resultsLen, perPage int, lastCursorVal any) CursorPage
// CursorPage.HasNext    bool
// CursorPage.NextCursor string

// Placeholder format vars
qb.Dollar    // $1, $2 … (PostgreSQL)
qb.Question  // ?, ? …   (MySQL, SQLite)
qb.AtP       // @p1, @p2 … (SQL Server)
qb.Colon     // :1, :2 …   (Oracle)

// Filter constructors
qb.Exact(param)               AllowedFilter
qb.Partial(param)             AllowedFilter
qb.ExactOn(param, field)      AllowedFilter
qb.PartialOn(param, field)    AllowedFilter
qb.Scope(param, fn)           AllowedFilter

// Sort constructors
qb.Sort(param)                AllowedSort
qb.SortOn(param, field)       AllowedSort

// Include constructor
qb.Include(param, alias, joinSQL) AllowedInclude
```
