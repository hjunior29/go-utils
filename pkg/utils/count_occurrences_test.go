package utils

import (
	"testing"
)

func TestCountOccurrencesTable(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		needle   string
		expected int
	}{
		{
			name:     "normal occurrence",
			s:        "banana",
			needle:   "ana",
			expected: 1,
		},
		{
			name:     "multiple occurrences",
			s:        "hello hello hello",
			needle:   "hello",
			expected: 3,
		},
		{
			name:     "non-overlapping check",
			s:        "aaaa",
			needle:   "aa",
			expected: 2,
		},
		{
			name:     "empty needle",
			s:        "banana",
			needle:   "",
			expected: 0,
		},
		{
			name:     "empty string and empty needle",
			s:        "",
			needle:   "",
			expected: 0,
		},
		{
			name:     "needle longer than source",
			s:        "cat",
			needle:   "caterpillar",
			expected: 0,
		},
		{
			name:     "absence of needle",
			s:        "abcdef",
			needle:   "xyz",
			expected: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := CountOccurrences(tc.s, tc.needle)
			if actual != tc.expected {
				t.Errorf("CountOccurrences(%q, %q) = %d; expected %d", tc.s, tc.needle, actual, tc.expected)
			}
		})
	}
}
