package utils

import (
	"strings"
)

// RemovePrefix removes a prefix from the string exactly once when present.
func RemovePrefix(s, prefix string) string {
	if prefix == "" {
		return s
	}
	if strings.HasPrefix(s, prefix) {
		return s[len(prefix):]
	}
	return s
}
