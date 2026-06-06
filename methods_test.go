package querybuilder_test

import (
	"net/url"
	"strings"
	"testing"

	qb "github.com/codeaddictx10/query-builder"
)

func TestSort(t *testing.T) {
	tests := []struct {
		name      string
		sortParam string
		wantOrder string
	}{
		{"ASC when no prefix", "name", "ORDER BY name ASC"},
		{"DESC when minus prefix", "-name", "ORDER BY name DESC"},
		{"unregistered sort ignored", "email", "SELECT * FROM users"},
		{"multiple fields", "name,-created_at", "ORDER BY name ASC, created_at DESC"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sql, _ := build(t, qb.For("users", p("sort", tc.sortParam)).
				AllowedSorts(qb.Sort("name"), qb.Sort("created_at")), "*")

			if !strings.Contains(sql, tc.wantOrder) {
				t.Errorf("sql = %q; want it to contain %q", sql, tc.wantOrder)
			}
		})
	}
}

func TestIncludeAutoJoinFromFilter(t *testing.T) {
	tests := []struct {
		name      string
		params    url.Values
		wantJoin  bool
		wantWhere string
	}{
		{
			name:      "filter on dot field adds JOIN",
			params:    p("filter[posts_title]", "hello"),
			wantJoin:  true,
			wantWhere: "posts.title = $1",
		},
		{
			name:      "filter on local field does not add JOIN",
			params:    p("filter[name]", "bob"),
			wantJoin:  false,
			wantWhere: "name = $1",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sql, _ := build(t, qb.For("users", tc.params).
				AllowedIncludes(qb.Include("posts", "posts", postsJoin)).
				AllowedFilters(
					qb.Exact("name"),
					qb.ExactOn("posts_title", "posts.title"),
				), "*")

			if hasJoin := strings.Contains(sql, postsJoin); hasJoin != tc.wantJoin {
				t.Errorf("join present = %v; want %v | sql: %s", hasJoin, tc.wantJoin, sql)
			}
			if !strings.Contains(sql, tc.wantWhere) {
				t.Errorf("sql = %q; want it to contain %q", sql, tc.wantWhere)
			}
		})
	}
}

func TestIncludeResolutionOrderIndependent(t *testing.T) {
	// AllowedFilters called BEFORE AllowedIncludes — JOIN must still be added.
	sql, _ := build(t, qb.For("users", p("filter[posts_title]", "hello")).
		AllowedFilters(qb.ExactOn("posts_title", "posts.title")).
		AllowedIncludes(qb.Include("posts", "posts", postsJoin)), "*")

	if !strings.Contains(sql, postsJoin) {
		t.Errorf("expected JOIN even when AllowedFilters precedes AllowedIncludes; sql: %s", sql)
	}
}

func TestJoinDeduplication(t *testing.T) {
	params := url.Values{}
	params.Set("filter[posts_title]", "hello")
	params.Set("sort", "posts_created")

	sql, _ := build(t, qb.For("users", params).
		AllowedIncludes(qb.Include("posts", "posts", postsJoin)).
		AllowedFilters(qb.ExactOn("posts_title", "posts.title")).
		AllowedSorts(qb.SortOn("posts_created", "posts.created_at")), "*")

	if count := strings.Count(sql, postsJoin); count != 1 {
		t.Errorf("JOIN appeared %d times; want exactly 1 | sql: %s", count, sql)
	}
}

func TestExplicitInclude(t *testing.T) {
	sql, _ := build(t, qb.For("users", p("include", "posts")).
		AllowedIncludes(qb.Include("posts", "posts", postsJoin)), "*")

	if !strings.Contains(sql, postsJoin) {
		t.Errorf("sql = %q; want JOIN from explicit include", sql)
	}
}

func TestPaginate(t *testing.T) {
	tests := []struct {
		name        string
		page        int
		perPage     int
		wantLimit   string
		wantOffset  string
		wantOffsetN int
	}{
		{"first page", 1, 10, "LIMIT $1", "OFFSET $2", 0},
		{"second page", 2, 10, "LIMIT $1", "OFFSET $2", 10},
		{"third page", 3, 25, "LIMIT $1", "OFFSET $2", 50},
		{"page < 1 treated as page 1", 0, 5, "LIMIT $1", "OFFSET $2", 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sql, args := build(t, qb.For("users", url.Values{}).
				Paginate(tc.page, tc.perPage), "*")

			if !strings.Contains(sql, tc.wantLimit) {
				t.Errorf("sql = %q; want %q", sql, tc.wantLimit)
			}
			if !strings.Contains(sql, tc.wantOffset) {
				t.Errorf("sql = %q; want %q", sql, tc.wantOffset)
			}
			if len(args) != 2 {
				t.Fatalf("len(args) = %d; want 2", len(args))
			}
			if args[0] != tc.perPage {
				t.Errorf("LIMIT arg = %v; want %d", args[0], tc.perPage)
			}
			if args[1] != tc.wantOffsetN {
				t.Errorf("OFFSET arg = %v; want %d", args[1], tc.wantOffsetN)
			}
		})
	}
}

func TestGroupBy(t *testing.T) {
	sql, args, err := qb.For("orders", url.Values{}).
		GroupBy("status").
		Build("status, COUNT(*) AS total")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sql, "GROUP BY status") {
		t.Errorf("sql = %q; want GROUP BY status", sql)
	}
	if len(args) != 0 {
		t.Errorf("expected no args, got %v", args)
	}
}

func TestHaving(t *testing.T) {
	sql, args, err := qb.For("orders", url.Values{}).
		GroupBy("status").
		Having("COUNT(*) > ?", 5).
		Build("status, COUNT(*) AS total")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sql, "GROUP BY status") {
		t.Errorf("sql = %q; want GROUP BY status", sql)
	}
	if !strings.Contains(sql, "HAVING COUNT(*) > $1") {
		t.Errorf("sql = %q; want HAVING COUNT(*) > $1", sql)
	}
	if len(args) != 1 || args[0] != 5 {
		t.Errorf("args = %v; want [5]", args)
	}
}

func TestGroupByHavingWithFilters(t *testing.T) {
	// WHERE=$1  HAVING=$2,$3  LIMIT=$4  OFFSET=$5
	sql, args, err := qb.For("orders", p("filter[status]", "active")).
		AllowedFilters(qb.Exact("status")).
		GroupBy("status", "user_id").
		Having("COUNT(*) >= ?", 3).
		Having("SUM(total) < ?", 1000).
		Paginate(1, 20).
		Build("status, user_id, COUNT(*)")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sql, "WHERE status = $1") {
		t.Errorf("sql = %q; want WHERE status = $1", sql)
	}
	if !strings.Contains(sql, "GROUP BY status, user_id") {
		t.Errorf("sql = %q; want GROUP BY status, user_id", sql)
	}
	if !strings.Contains(sql, "HAVING COUNT(*) >= $2 AND SUM(total) < $3") {
		t.Errorf("sql = %q; want HAVING ... $2 ... $3", sql)
	}
	if !strings.Contains(sql, "LIMIT $4") {
		t.Errorf("sql = %q; want LIMIT $4", sql)
	}
	if !strings.Contains(sql, "OFFSET $5") {
		t.Errorf("sql = %q; want OFFSET $5", sql)
	}
	if len(args) != 5 {
		t.Fatalf("len(args) = %d; want 5", len(args))
	}
	if args[0] != "active" || args[1] != 3 || args[2] != 1000 || args[3] != 20 || args[4] != 0 {
		t.Errorf("args = %v; want [active 3 1000 20 0]", args)
	}
}

func TestGroupByHavingOrdering(t *testing.T) {
	// SQL clause order must be: WHERE → GROUP BY → HAVING → ORDER BY
	sql, _, err := qb.For("orders", p("filter[user_id]", "42", "sort", "status")).
		AllowedFilters(qb.Exact("user_id")).
		GroupBy("status").
		Having("COUNT(*) > ?", 1).
		AllowedSorts(qb.Sort("status")).
		Build("status, COUNT(*)")
	if err != nil {
		t.Fatal(err)
	}
	wherePos := strings.Index(sql, "WHERE")
	groupPos := strings.Index(sql, "GROUP BY")
	havingPos := strings.Index(sql, "HAVING")
	orderPos := strings.Index(sql, "ORDER BY")
	if !(wherePos < groupPos && groupPos < havingPos && havingPos < orderPos) {
		t.Errorf("clause order wrong in sql = %q", sql)
	}
}

func TestPaginateArgIndexing(t *testing.T) {
	// Two filter conditions occupy $1/$2; LIMIT must be $3, OFFSET $4.
	sql, args := build(t, qb.For("users", p("filter[name]", "alice", "filter[status]", "active")).
		AllowedFilters(qb.Exact("name"), qb.Exact("status")).
		Paginate(2, 20), "*")

	if !strings.Contains(sql, "LIMIT $3") {
		t.Errorf("sql = %q; want LIMIT $3", sql)
	}
	if !strings.Contains(sql, "OFFSET $4") {
		t.Errorf("sql = %q; want OFFSET $4", sql)
	}
	if len(args) != 4 {
		t.Fatalf("len(args) = %d; want 4", len(args))
	}
	if args[2] != 20 {
		t.Errorf("LIMIT arg = %v; want 20", args[2])
	}
	if args[3] != 20 {
		t.Errorf("OFFSET arg = %v; want 20", args[3])
	}
}
