package querybuilder_test

import (
	"net/url"
	"strings"
	"testing"

	qb "github.com/codeaddictx10/query-builder"
)

func TestAddOrGroup(t *testing.T) {
	t.Run("single OR group in chain", func(t *testing.T) {
		sql, args, err := qb.For("users", url.Values{}).
			AddOrGroup(
				qb.Cond{SQL: "name = ?", Arg: "alice"},
				qb.Cond{SQL: "email = ?", Arg: "alice@example.com"},
			).
			Build("*")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(sql, "(name = $1 OR email = $2)") {
			t.Errorf("sql = %q; want (name = $1 OR email = $2)", sql)
		}
		if len(args) != 2 || args[0] != "alice" || args[1] != "alice@example.com" {
			t.Errorf("args = %v; want [alice alice@example.com]", args)
		}
	})

	t.Run("OR group AND-ed with exact filter", func(t *testing.T) {
		sql, args, err := qb.For("users", p("filter[role]", "admin")).
			AddOrGroup(
				qb.Cond{SQL: "name ILIKE ?", Arg: "%alice%"},
				qb.Cond{SQL: "email ILIKE ?", Arg: "%alice%"},
			).
			AllowedFilters(qb.Exact("role")).
			Build("*")
		if err != nil {
			t.Fatal(err)
		}
		// OR group occupies $1, $2; role filter gets $3
		if !strings.Contains(sql, "(name ILIKE $1 OR email ILIKE $2)") {
			t.Errorf("sql = %q; want OR group with $1/$2", sql)
		}
		if !strings.Contains(sql, "role = $3") {
			t.Errorf("sql = %q; want role = $3", sql)
		}
		if len(args) != 3 {
			t.Fatalf("len(args) = %d; want 3", len(args))
		}
	})

	t.Run("OR group inside Scope filter", func(t *testing.T) {
		sql, args, err := qb.For("users", p("filter[search]", "bob")).
			AllowedFilters(
				qb.Scope("search", func(b *qb.QueryBuilder, val string) {
					b.AddOrGroup(
						qb.Cond{SQL: "name ILIKE ?", Arg: "%" + val + "%"},
						qb.Cond{SQL: "email ILIKE ?", Arg: "%" + val + "%"},
					)
				}),
			).
			Build("*")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(sql, "(name ILIKE $1 OR email ILIKE $2)") {
			t.Errorf("sql = %q; want OR group", sql)
		}
		if len(args) != 2 || args[0] != "%bob%" || args[1] != "%bob%" {
			t.Errorf("args = %v; want [%%bob%% %%bob%%]", args)
		}
	})

	t.Run("OR group uses active placeholder format", func(t *testing.T) {
		sql, _, err := qb.For("users", url.Values{}).
			WithPlaceholderFormat(qb.Question).
			AddOrGroup(
				qb.Cond{SQL: "name = ?", Arg: "alice"},
				qb.Cond{SQL: "email = ?", Arg: "alice@example.com"},
			).
			Build("*")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(sql, "(name = ? OR email = ?)") {
			t.Errorf("sql = %q; want (name = ? OR email = ?)", sql)
		}
	})

	t.Run("empty AddOrGroup is a no-op", func(t *testing.T) {
		sql, args, err := qb.For("users", url.Values{}).AddOrGroup().Build("*")
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(sql, "WHERE") {
			t.Errorf("sql = %q; expected no WHERE clause", sql)
		}
		if len(args) != 0 {
			t.Errorf("expected no args, got %v", args)
		}
	})
}
