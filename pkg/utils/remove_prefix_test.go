package utils

import (
	"testing"
)

func TestRemovePrefix(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		prefix   string
		expected string
	}{
		{
			name:     "Standard removal",
			s:        "unhappy",
			prefix:   "un",
			expected: "happy",
		},
		{
			name:     "Prefix not present",
			s:        "happy",
			prefix:   "un",
			expected: "happy",
		},
		{
			name:     "Empty string",
			s:        "",
			prefix:   "un",
			expected: "",
		},
		{
			name:     "Empty prefix",
			s:        "happy",
			prefix:   "",
			expected: "happy",
		},
		{
			name:     "Exact match",
			s:        "prefix",
			prefix:   "prefix",
			expected: "",
		},
		{
			name:     "Partial match only",
			s:        "pre",
			prefix:   "prefix",
			expected: "pre",
		},
		{
			name:     "Multiple occurrences remove only once",
			s:        "ababab",
			prefix:   "ab",
			expected: "abab",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := RemovePrefix(tc.s, tc.prefix)
			if actual != tc.expected {
				t.Errorf("RemovePrefix(%q, %q) = %q; expected %q", tc.s, tc.prefix, actual, tc.expected)
			}
		})
	}
}
