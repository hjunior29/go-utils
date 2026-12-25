package utils

import (
	"strings"
)

// FirstNonBlank returns the first nonblank string in a sequence,
// or an empty string and false if no nonblank string is found.
// A string is considered blank if it is empty or consists entirely of whitespace.
func FirstNonBlank(values ...string) (string, bool) {
	for _, val := range values {
		if !firstNonBlankIsBlank(val) {
			return val, true
		}
	}
	return "", false
}

// firstNonBlankIsBlank checks whether a string is empty or consists entirely of whitespace.
func firstNonBlankIsBlank(s string) bool {
	for _, r := range s {
		if !strings.ContainsRune(" \t\n\r\v\f", r) {
			return false
		}
	}
	return true
}
