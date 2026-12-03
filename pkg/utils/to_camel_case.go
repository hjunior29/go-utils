package utils

import (
	"strings"
	"unicode"
)

// ToCamelCase converts underscore-separated ASCII words to lower camelCase, ignoring empty segments.
func ToCamelCase(input string) string {
	if input == "" {
		return ""
	}

	var segments []string
	var current strings.Builder

	for _, r := range input {
		if r == '_' {
			if current.Len() > 0 {
				segments = append(segments, current.String())
				current.Reset()
			}
		} else {
			current.WriteRune(r)
		}
	}
	if current.Len() > 0 {
		segments = append(segments, current.String())
	}

	if len(segments) == 0 {
		return ""
	}

	var result strings.Builder
	for i, seg := range segments {
		lowerSeg := toCamelCaseNormalizeSegment(seg)
		if lowerSeg == "" {
			continue
		}

		if i == 0 || result.Len() == 0 {
			result.WriteString(toCamelCaseLowerCaseFirst(lowerSeg))
		} else {
			result.WriteString(toCamelCaseTitleCaseFirst(lowerSeg))
		}
	}

	return result.String()
}

func toCamelCaseNormalizeSegment(s string) string {
	var sb strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			sb.WriteRune(r)
		}
	}
	return sb.String()
}

func toCamelCaseLowerCaseFirst(s string) string {
	runines := []rune(s)
	if len(runines) == 0 {
		return ""
	}
	runines[0] = unicode.ToLower(runines[0])
	return string(runines)
}

func toCamelCaseTitleCaseFirst(s string) string {
	runines := []rune(s)
	if len(runines) == 0 {
		return ""
	}
	runines[0] = unicode.ToUpper(runines[0])
	return string(runines)
}
