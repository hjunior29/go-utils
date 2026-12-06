package utils

import (
	"strings"
)

// EscapeHtml escapes ampersand, less-than, greater-than, double quote, and apostrophe in text.
func EscapeHtml(input string) string {
	var builder strings.Builder
	for _, r := range input {
		switch r {
		case '&':
			builder.WriteString("&amp;")
		case '<':
			builder.WriteString("&lt;")
		case '>':
			builder.WriteString("&gt;")
		case '"':
			builder.WriteString("&quot;")
		case '\'':
			builder.WriteString("&#39;")
		default:
			builder.WriteRune(r)
		}
	}
	return builder.String()
}
