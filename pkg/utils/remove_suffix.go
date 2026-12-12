package utils

import (
	"strings"
)

// RemoveSuffix removes the specified suffix from the given string exactly once
// if the string ends with that suffix. Otherwise, it returns the original string.
func RemoveSuffix(s, suffix string) string {
	if suffix == "" {
		return s
	}
	if strings.HasSuffix(s, suffix) {
		return s[:len(s)-len(suffix)]
	}
	return s
}
