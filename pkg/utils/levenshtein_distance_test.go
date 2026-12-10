package utils

import (
	"testing"
)

func TestLevenshteinDistanceBasic(t *testing.T) {
	tests := []struct {
		s1       string
		s2       string
		expected int
	}{
		{
			s1:       "",
			s2:       "",
			expected: 0,
		},
		{
			s1:       "abc",
			s2:       "",
			expected: 3,
		},
		{
			s1:       "",
			s2:       "xyz",
			expected: 3,
		},
		{
			s1:       "kitten",
			s2:       "sitting",
			expected: 3,
		},
		{
			s1:       "flaw",
			s2:       "lawn",
			expected: 2,
		},
		{
			s1:       "intention",
			s2:       "execution",
			expected: 5,
		},
		{
			s1:       "unicode",
			s2:       "unicode",
			expected: 0,
		},
		{
			s1:       "こんにちは",
			s2:       "こんにちわ",
			expected: 1,
		},
	}

	for _, tt := range tests {
		actual := LevenshteinDistance(tt.s1, tt.s2)
		if actual != tt.expected {
			t.Errorf("LevenshteinDistance(%q, %q) = %d; expected %d", tt.s1, tt.s2, actual, tt.expected)
		}
	}
}
