package querybuilder

import (
	"encoding/base64"
	"fmt"
)

// CursorPage reports whether a next page exists and carries the token
// to pass as ?cursor= in the next request.
type CursorPage struct {
	HasNext    bool
	NextCursor string // empty when HasNext is false
}

// NextCursorPage determines pagination state after executing a CursorPaginate
// query. resultsLen is the number of rows the query returned (up to perPage+1).
// lastCursorVal is the cursor-column value of the last item on the current page
// — typically results[min(len(results), perPage)-1].CursorField.
//
// When HasNext is true, trim the result slice to perPage before sending it to
// the client; the extra row was only fetched to detect the next page.
func NextCursorPage(resultsLen, perPage int, lastCursorVal any) CursorPage {
	if resultsLen <= perPage {
		return CursorPage{}
	}
	return CursorPage{
		HasNext:    true,
		NextCursor: EncodeCursor(lastCursorVal),
	}
}

// EncodeCursor encodes a cursor value to a URL-safe base64 token.
// val is converted to its string representation via fmt.Sprintf before encoding,
// so integers, UUIDs, timestamps (as strings), and other scalar types all work.
func EncodeCursor(val any) string {
	return base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf("%v", val)))
}

// DecodeCursor decodes a token produced by EncodeCursor back to its original
// string representation. Returns an empty string if token is empty or malformed.
func DecodeCursor(token string) string {
	if token == "" {
		return ""
	}
	b, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return ""
	}
	return string(b)
}

// CursorPaginate configures cursor-based pagination — the recommended mode for
// large or frequently updated datasets (no OFFSET scan).
//
// col is the indexed, sortable column that acts as the cursor position (e.g.
// "id" or "users.created_at"). It must also appear in the ORDER BY clause;
// if no sorts are registered via AllowedSorts, ORDER BY col ASC is added
// automatically.
//
// If ?cursor= is present in the request params, a WHERE condition is added:
//
//	col > decoded_cursor_value
//
// LIMIT is set to perPage+1 so NextCursorPage can detect whether more rows
// exist without an extra COUNT query. Trim the result slice to perPage before
// returning it to the client.
//
// CursorPaginate and Paginate are mutually exclusive; the last call wins.
func (qb *QueryBuilder) CursorPaginate(col string, perPage int) *QueryBuilder {
	qb.cursorCol = col
	qb.cursorPerPage = perPage
	limit := perPage + 1
	qb.limitVal = &limit
	qb.offsetVal = nil // clear any offset set by a prior Paginate call
	return qb
}
