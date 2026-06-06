package querybuilder

import (
	"fmt"
	"regexp"
)

// validTableRe matches "table" or "schema.table" — letters, digits, underscore only.
var validTableRe = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*(\.[a-zA-Z_][a-zA-Z0-9_]*)?$`)

func validateTable(t string) error {
	if !validTableRe.MatchString(t) {
		return fmt.Errorf("querybuilder: %q is not a valid table identifier", t)
	}
	return nil
}

// validateColumns allows the characters that cover realistic SELECT lists:
// identifiers, dot-notation, wildcards, comma-separated lists, and aggregate
// functions like COUNT(*). Single/double quotes, semicolons, and dashes are
// rejected to prevent injection.
func validateColumns(cols string) error {
	for _, r := range cols {
		if !isSafeColChar(r) {
			return fmt.Errorf("querybuilder: unsafe character %q in columns %q", r, cols)
		}
	}
	return nil
}

func isSafeColChar(r rune) bool {
	return (r >= 'a' && r <= 'z') ||
		(r >= 'A' && r <= 'Z') ||
		(r >= '0' && r <= '9') ||
		r == '_' || r == '.' || r == '*' || r == ',' || r == ' ' || r == '(' || r == ')'
}
