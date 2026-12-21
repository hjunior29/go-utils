package utils

import (
	"strings"
	"unicode/utf8"
)

func PadLeft(s string, length int, padChar rune) string {
	currentLength := utf8.RuneCountInString(s)
	if currentLength >= length {
		return s
	}

	padString := string(padChar)
	paddingNeeded := length - currentLength

	var sb strings.Builder
	sb.Grow(len(padString)*paddingNeeded + len(s))

	for i := 0; i < paddingNeeded; i++ {
		sb.WriteString(padString)
	}
	sb.WriteString(s)

	return sb.String()
}
