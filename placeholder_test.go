package querybuilder_test

import (
	"net/url"
	"strings"
	"testing"

	qb "github.com/codeaddictx10/query-builder"
)

func TestPlaceholderFormats(t *testing.T) {
	tests := []struct {
		name   string
		format qb.PlaceholderFormat
		// expected placeholders for a two-arg WHERE + LIMIT + OFFSET
		wantWhere  string
		wantLimit  string
		wantOffset string
	}{
		{
			name:       "Dollar (PostgreSQL default)",
			format:     qb.Dollar,
			wantWhere:  "name = $1",
			wantLimit:  "LIMIT $2",
			wantOffset: "OFFSET $3",
		},
		{
			name:       "Question (MySQL / SQLite)",
			format:     qb.Question,
			wantWhere:  "name = ?",
			wantLimit:  "LIMIT ?",
			wantOffset: "OFFSET ?",
		},
		{
			name:       "AtP (SQL Server)",
			format:     qb.AtP,
			wantWhere:  "name = @p1",
			wantLimit:  "LIMIT @p2",
			wantOffset: "OFFSET @p3",
		},
		{
			name:       "Colon (Oracle)",
			format:     qb.Colon,
			wantWhere:  "name = :1",
			wantLimit:  "LIMIT :2",
			wantOffset: "OFFSET :3",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sql, args, err := qb.For("users", p("filter[name]", "alice")).
				WithPlaceholderFormat(tc.format).
				AllowedFilters(qb.Exact("name")).
				Paginate(1, 10).
				Build("*")
			if err != nil {
				t.Fatalf("Build error: %v", err)
			}

			for _, want := range []string{tc.wantWhere, tc.wantLimit, tc.wantOffset} {
				if !strings.Contains(sql, want) {
					t.Errorf("sql = %q; want it to contain %q", sql, want)
				}
			}
			if len(args) != 3 {
				t.Fatalf("len(args) = %d; want 3", len(args))
			}
		})
	}
}

func TestDollarIsDefault(t *testing.T) {
	sql, _, err := qb.For("users", url.Values{}).
		AllowedFilters(qb.Exact("name")).
		Build("*")
	// No filter active — just verify Dollar placeholders appear in a
	// Paginate call without explicitly setting WithPlaceholderFormat.
	sql, _, err = qb.For("users", p("filter[name]", "alice")).
		AllowedFilters(qb.Exact("name")).
		Paginate(1, 5).
		Build("*")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(sql, "$1") {
		t.Errorf("expected Dollar placeholders by default; sql = %q", sql)
	}
}

func TestPlaceholderFormatWithMultipleArgs(t *testing.T) {
	// MySQL: two filters + paginate → ?, ?, ?, ?
	sql, args, err := qb.For("users", p("filter[name]", "alice", "filter[status]", "active")).
		WithPlaceholderFormat(qb.Question).
		AllowedFilters(qb.Exact("name"), qb.Exact("status")).
		Paginate(2, 10).
		Build("*")
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Count(sql, "?")
	if got != 4 {
		t.Errorf("expected 4 '?' placeholders, got %d | sql: %s", got, sql)
	}
	if len(args) != 4 {
		t.Errorf("expected 4 args, got %d", len(args))
	}
}
