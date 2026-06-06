package querybuilder_test

import (
	"net/url"
	"strings"
	"testing"

	qb "github.com/codeaddictx10/query-builder"
)

func TestEncodeCursorDecodeCursor(t *testing.T) {
	cases := []struct {
		val  any
		want string
	}{
		{100, "100"},
		{"abc-uuid-xyz", "abc-uuid-xyz"},
		{"2024-01-15T10:30:00Z", "2024-01-15T10:30:00Z"},
		{0, "0"},
	}
	for _, tc := range cases {
		token := qb.EncodeCursor(tc.val)
		if token == "" {
			t.Errorf("EncodeCursor(%v) returned empty string", tc.val)
		}
		if strings.ContainsAny(token, "+/=") {
			t.Errorf("EncodeCursor(%v) = %q; must be URL-safe (no +, /, =)", tc.val, token)
		}
		got := qb.DecodeCursor(token)
		if got != tc.want {
			t.Errorf("DecodeCursor(EncodeCursor(%v)) = %q; want %q", tc.val, got, tc.want)
		}
	}
}

func TestDecodeCursorInvalid(t *testing.T) {
	if got := qb.DecodeCursor(""); got != "" {
		t.Errorf("DecodeCursor(\"\") = %q; want \"\"", got)
	}
	if got := qb.DecodeCursor("!!!not-base64!!!"); got != "" {
		t.Errorf("DecodeCursor(invalid) = %q; want \"\"", got)
	}
}

func TestCursorPaginateFirstPage(t *testing.T) {
	// No ?cursor= param: no WHERE condition, just LIMIT perPage+1 (=21).
	sql, args := build(t, qb.For("users", url.Values{}).
		CursorPaginate("id", 20), "*")

	if strings.Contains(sql, "WHERE") {
		t.Errorf("first page should have no WHERE; sql = %q", sql)
	}
	if !strings.Contains(sql, "ORDER BY id ASC") {
		t.Errorf("sql = %q; want ORDER BY id ASC", sql)
	}
	if !strings.Contains(sql, "LIMIT $1") {
		t.Errorf("sql = %q; want LIMIT $1", sql)
	}
	if len(args) != 1 {
		t.Fatalf("len(args) = %d; want 1 (LIMIT)", len(args))
	}
	if args[0] != 21 {
		t.Errorf("LIMIT arg = %v; want 21 (perPage+1)", args[0])
	}
}

func TestCursorPaginateNextPage(t *testing.T) {
	// ?cursor= present: WHERE id > $1, ORDER BY id ASC, LIMIT $2.
	cursor := qb.EncodeCursor(100)
	params := url.Values{"cursor": {cursor}}

	sql, args := build(t, qb.For("users", params).
		CursorPaginate("id", 20), "*")

	if !strings.Contains(sql, "WHERE id > $1") {
		t.Errorf("sql = %q; want WHERE id > $1", sql)
	}
	if !strings.Contains(sql, "ORDER BY id ASC") {
		t.Errorf("sql = %q; want ORDER BY id ASC", sql)
	}
	if !strings.Contains(sql, "LIMIT $2") {
		t.Errorf("sql = %q; want LIMIT $2", sql)
	}
	if len(args) != 2 {
		t.Fatalf("len(args) = %d; want 2 (cursor + LIMIT)", len(args))
	}
	if args[0] != "100" {
		t.Errorf("cursor arg = %v; want \"100\"", args[0])
	}
	if args[1] != 21 {
		t.Errorf("LIMIT arg = %v; want 21", args[1])
	}
}

func TestCursorPaginateWithFilters(t *testing.T) {
	// Filter occupies $1; cursor WHERE gets $2; LIMIT gets $3.
	cursor := qb.EncodeCursor(50)
	params := url.Values{
		"filter[status]": {"active"},
		"cursor":         {cursor},
	}

	sql, args := build(t, qb.For("users", params).
		AllowedFilters(qb.Exact("status")).
		CursorPaginate("id", 10), "*")

	if !strings.Contains(sql, "status = $1") {
		t.Errorf("sql = %q; want status = $1", sql)
	}
	if !strings.Contains(sql, "id > $2") {
		t.Errorf("sql = %q; want id > $2", sql)
	}
	if !strings.Contains(sql, "LIMIT $3") {
		t.Errorf("sql = %q; want LIMIT $3", sql)
	}
	if len(args) != 3 {
		t.Fatalf("len(args) = %d; want 3", len(args))
	}
	if args[0] != "active" {
		t.Errorf("args[0] = %v; want active", args[0])
	}
	if args[1] != "50" {
		t.Errorf("args[1] = %v; want \"50\"", args[1])
	}
	if args[2] != 11 {
		t.Errorf("args[2] = %v; want 11 (perPage+1)", args[2])
	}
}

func TestCursorPaginateRespectsExplicitSort(t *testing.T) {
	// When explicit sorts are registered, the auto "ORDER BY col ASC" is suppressed.
	sql, _ := build(t, qb.For("users", p("sort", "name")).
		AllowedSorts(qb.Sort("name")).
		CursorPaginate("id", 20), "*")

	if !strings.Contains(sql, "ORDER BY name ASC") {
		t.Errorf("sql = %q; want ORDER BY name ASC", sql)
	}
	if strings.Contains(sql, "ORDER BY id ASC") {
		t.Errorf("sql = %q; must not auto-add ORDER BY id ASC when explicit sort is active", sql)
	}
}

func TestCursorPaginateQuestionFormat(t *testing.T) {
	cursor := qb.EncodeCursor(42)
	params := url.Values{"cursor": {cursor}}

	sql, args := build(t, qb.For("users", params).
		WithPlaceholderFormat(qb.Question).
		CursorPaginate("id", 5), "*")

	if !strings.Contains(sql, "WHERE id > ?") {
		t.Errorf("sql = %q; want WHERE id > ?", sql)
	}
	if !strings.Contains(sql, "LIMIT ?") {
		t.Errorf("sql = %q; want LIMIT ?", sql)
	}
	if len(args) != 2 || args[0] != "42" || args[1] != 6 {
		t.Errorf("args = %v; want [42 6]", args)
	}
}

func TestCursorPaginateNoOffsetInSQL(t *testing.T) {
	// CursorPaginate must never emit an OFFSET clause.
	sql, _ := build(t, qb.For("users", url.Values{}).
		CursorPaginate("id", 20), "*")

	if strings.Contains(sql, "OFFSET") {
		t.Errorf("sql = %q; cursor pagination must not emit OFFSET", sql)
	}
}

func TestNextCursorPageNoNext(t *testing.T) {
	page := qb.NextCursorPage(10, 10, 999)
	if page.HasNext {
		t.Error("expected HasNext = false when resultsLen <= perPage")
	}
	if page.NextCursor != "" {
		t.Errorf("NextCursor = %q; want empty", page.NextCursor)
	}
}

func TestNextCursorPageHasNext(t *testing.T) {
	page := qb.NextCursorPage(21, 20, 100)
	if !page.HasNext {
		t.Error("expected HasNext = true when resultsLen > perPage")
	}
	if page.NextCursor == "" {
		t.Error("expected non-empty NextCursor")
	}
	if got := qb.DecodeCursor(page.NextCursor); got != "100" {
		t.Errorf("decoded cursor = %q; want \"100\"", got)
	}
}

func TestNextCursorPageFewerThanPerPage(t *testing.T) {
	page := qb.NextCursorPage(3, 20, "uuid-xyz")
	if page.HasNext {
		t.Error("expected HasNext = false when resultsLen < perPage")
	}
}

func TestOffsetPaginateStillWorks(t *testing.T) {
	// Paginate (offset mode) must still produce LIMIT + OFFSET and no cursor WHERE.
	sql, args := build(t, qb.For("users", url.Values{}).
		Paginate(2, 15), "*")

	if strings.Contains(sql, "WHERE") {
		t.Errorf("offset paginate should not add WHERE; sql = %q", sql)
	}
	if !strings.Contains(sql, "LIMIT $1") {
		t.Errorf("sql = %q; want LIMIT $1", sql)
	}
	if !strings.Contains(sql, "OFFSET $2") {
		t.Errorf("sql = %q; want OFFSET $2", sql)
	}
	if len(args) != 2 || args[0] != 15 || args[1] != 15 {
		t.Errorf("args = %v; want [15 15]", args)
	}
}
