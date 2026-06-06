package querybuilder_test

import (
	"net/url"
	"strings"
	"testing"

	qb "github.com/codeaddictx10/query-builder"
)

func TestExactFilter(t *testing.T) {
	tests := []struct {
		name    string
		params  url.Values
		wantSQL string
		wantArg any
	}{
		{
			name:    "matches filter param",
			params:  p("filter[name]", "alice"),
			wantSQL: "WHERE name = $1",
			wantArg: "alice",
		},
		{
			name:    "unregistered param is ignored",
			params:  p("filter[email]", "alice@example.com"),
			wantSQL: "SELECT * FROM users",
			wantArg: nil,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sql, args := build(t, qb.For("users", tc.params).
				AllowedFilters(qb.Exact("name")), "*")

			if !strings.Contains(sql, tc.wantSQL) {
				t.Errorf("sql = %q; want it to contain %q", sql, tc.wantSQL)
			}
			if tc.wantArg != nil {
				if len(args) != 1 || args[0] != tc.wantArg {
					t.Errorf("args = %v; want [%v]", args, tc.wantArg)
				}
			} else if len(args) != 0 {
				t.Errorf("expected no args, got %v", args)
			}
		})
	}
}

func TestPartialFilter(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantArg string
	}{
		{"wraps in percent signs", "ali", "%ali%"},
		{"empty value", "", "%%"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sql, args := build(t, qb.For("users", p("filter[name]", tc.input)).
				AllowedFilters(qb.Partial("name")), "*")

			if !strings.Contains(sql, "WHERE name ILIKE $1") {
				t.Errorf("sql = %q; want WHERE name ILIKE $1", sql)
			}
			if len(args) != 1 || args[0] != tc.wantArg {
				t.Errorf("args = %v; want [%s]", args, tc.wantArg)
			}
		})
	}
}

func TestExactOn(t *testing.T) {
	sql, args := build(t, qb.For("users", p("filter[email_addr]", "bob@example.com")).
		AllowedFilters(qb.ExactOn("email_addr", "users.email")), "*")

	if !strings.Contains(sql, "users.email = $1") {
		t.Errorf("sql = %q; want users.email = $1", sql)
	}
	if len(args) != 1 || args[0] != "bob@example.com" {
		t.Errorf("args = %v; want [bob@example.com]", args)
	}
}

func TestPartialFilterLikeOp(t *testing.T) {
	tests := []struct {
		name   string
		format qb.PlaceholderFormat
		wantOp string
	}{
		{"Dollar uses ILIKE", qb.Dollar, "ILIKE"},
		{"Question uses LIKE", qb.Question, "LIKE"},
		{"AtP uses LIKE", qb.AtP, "LIKE"},
		{"Colon uses LIKE", qb.Colon, "LIKE"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sql, _, err := qb.For("users", p("filter[name]", "alice")).
				WithPlaceholderFormat(tc.format).
				AllowedFilters(qb.Partial("name")).
				Build("*")
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(sql, "name "+tc.wantOp) {
				t.Errorf("sql = %q; want operator %q", sql, tc.wantOp)
			}
		})
	}
}

func TestScopeFilter(t *testing.T) {
	sql, args := build(t, qb.For("users", p("filter[active]", "true")).
		AllowedFilters(qb.Scope("active", func(b *qb.QueryBuilder, val string) {
			if val == "true" {
				b.AddRawCondition("deleted_at IS NULL")
			}
		})), "*")

	if !strings.Contains(sql, "deleted_at IS NULL") {
		t.Errorf("sql = %q; want deleted_at IS NULL", sql)
	}
	if len(args) != 0 {
		t.Errorf("scope with raw condition should produce no args, got %v", args)
	}
}
