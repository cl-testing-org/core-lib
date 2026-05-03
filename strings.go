package lib

import "strings"

// Title returns s with the first letter of each word capitalised.
func Title(s string) string { return strings.Title(s) } //nolint:staticcheck
