package utils

import (
	"strings"
)

// Slugify converts ASCII text to lowercase hyphen-separated alphanumeric words,
// collapses consecutive separators, and trims leading and trailing hyphens.
func Slugify(input string) string {
	var builder strings.Builder
	builder.Grow(len(input))

	lastWasHyphen := true

	for i := 0; i < len(input); i++ {
		ch := input[i]

		var mapped byte
		switch {
		case ch >= 'a' && ch <= 'z':
			mapped = ch
		case ch >= 'A' && ch <= 'Z':
			mapped = ch + 32
		case ch >= '0' && ch <= '9':
			mapped = ch
		default:
			mapped = '-'
		}

		if mapped == '-' {
			if !lastWasHyphen {
				builder.WriteByte('-')
				lastWasHyphen = true
			}
		} else {
			builder.WriteByte(mapped)
			lastWasHyphen = false
		}
	}

	result := builder.String()
	if lastWasHyphen && len(result) > 0 {
		result = strings.TrimRight(result, "-")
	}

	return result
}
