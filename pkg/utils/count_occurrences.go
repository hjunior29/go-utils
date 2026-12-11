package utils

import (
	"strings"
)

// CountOccurrences counts non-overlapping substring occurrences;
// an empty needle has zero occurrences.
func CountOccurrences(s, needle string) int {
	if needle == "" {
		return 0
	}
	return strings.Count(s, needle)
}
