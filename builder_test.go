package querybuilder_test

import (
	"net/url"
	"testing"

	qb "github.com/codeaddictx10/query-builder"
)

// build is a test helper that calls Build and fails immediately on error.
func build(t *testing.T, builder *qb.QueryBuilder, columns string) (string, []any) {
	t.Helper()
	sql, args, err := builder.Build(columns)
	if err != nil {
		t.Fatalf("Build error: %v", err)
	}
	return sql, args
}

// p builds url.Values from alternating key/value pairs.
func p(kv ...string) url.Values {
	v := url.Values{}
	for i := 0; i+1 < len(kv); i += 2 {
		v.Set(kv[i], kv[i+1])
	}
	return v
}

const postsJoin = "LEFT JOIN posts ON posts.user_id = users.id"

func TestBuildRejectsUnsafeTable(t *testing.T) {
	tests := []string{
		"users; DROP TABLE users",
		"users'",
		`"users"`,
		"users--",
		"a b",
	}
	for _, table := range tests {
		t.Run(table, func(t *testing.T) {
			_, _, err := qb.For(table, url.Values{}).Build("*")
			if err == nil {
				t.Errorf("expected error for table %q, got nil", table)
			}
		})
	}
}

func TestBuildAcceptsValidTable(t *testing.T) {
	tests := []string{"users", "public.users", "user_accounts", "_staging"}
	for _, table := range tests {
		t.Run(table, func(t *testing.T) {
			_, _, err := qb.For(table, url.Values{}).Build("*")
			if err != nil {
				t.Errorf("unexpected error for table %q: %v", table, err)
			}
		})
	}
}

func TestBuildRejectsUnsafeColumns(t *testing.T) {
	tests := []string{
		"id; DROP TABLE users",
		"id, name'",
		`id, "name"`,
		"id--name",
	}
	for _, cols := range tests {
		t.Run(cols, func(t *testing.T) {
			_, _, err := qb.For("users", url.Values{}).Build(cols)
			if err == nil {
				t.Errorf("expected error for columns %q, got nil", cols)
			}
		})
	}
}

func TestBuildAcceptsValidColumns(t *testing.T) {
	tests := []string{"*", "users.*", "id, name", "users.id, users.name", "COUNT(*)"}
	for _, cols := range tests {
		t.Run(cols, func(t *testing.T) {
			_, _, err := qb.For("users", url.Values{}).Build(cols)
			if err != nil {
				t.Errorf("unexpected error for columns %q: %v", cols, err)
			}
		})
	}
}
