package querybuilder

import "fmt"

// PlaceholderFormat generates SQL placeholder tokens and dialect-specific operators
// for a target database. Implement this interface to support any dialect not
// covered by the built-in vars below.
type PlaceholderFormat interface {
	// Placeholder returns the token for the argument at pos (1-indexed).
	Placeholder(pos int) string
	// LikeOp returns the case-insensitive LIKE operator for the dialect.
	// PostgreSQL uses ILIKE; all other dialects use LIKE.
	LikeOp() string
}

// Dollar produces PostgreSQL-style placeholders ($1, $2 …) and uses ILIKE.
// This is the default used by For().
var Dollar PlaceholderFormat = dollarFormat{}

// Question produces MySQL/SQLite-style placeholders (?, ? …) and uses LIKE.
var Question PlaceholderFormat = questionFormat{}

// AtP produces SQL Server-style placeholders (@p1, @p2 …) and uses LIKE.
var AtP PlaceholderFormat = atpFormat{}

// Colon produces Oracle-style placeholders (:1, :2 …) and uses LIKE.
var Colon PlaceholderFormat = colonFormat{}

type dollarFormat struct{}
type questionFormat struct{}
type atpFormat struct{}
type colonFormat struct{}

func (dollarFormat) Placeholder(pos int) string   { return fmt.Sprintf("$%d", pos) }
func (questionFormat) Placeholder(_ int) string   { return "?" }
func (atpFormat) Placeholder(pos int) string      { return fmt.Sprintf("@p%d", pos) }
func (colonFormat) Placeholder(pos int) string    { return fmt.Sprintf(":%d", pos) }

func (dollarFormat) LikeOp() string   { return "ILIKE" }
func (questionFormat) LikeOp() string { return "LIKE" }
func (atpFormat) LikeOp() string      { return "LIKE" }
func (colonFormat) LikeOp() string    { return "LIKE" }

// WithPlaceholderFormat overrides the placeholder style for this builder.
// Call it immediately after For() before any Allowed* methods.
//
//	qb.For("users", params).
//	    WithPlaceholderFormat(qb.Question).
//	    AllowedFilters(...)
func (qb *QueryBuilder) WithPlaceholderFormat(f PlaceholderFormat) *QueryBuilder {
	qb.placeholder = f
	return qb
}
