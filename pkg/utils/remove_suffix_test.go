package utils

import (
	"testing"
)

func TestRemoveSuffix(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		suffix   string
		expected string
	}{
		{
			name:     "Standard removal",
			s:        "filename.txt",
			suffix:   ".txt",
			expected: "filename",
		},
		{
			name:     "Suffix not present",
			s:        "filename.jpg",
			suffix:   ".txt",
			expected: "filename.jpg",
		},
		{
			name:     "Empty string input",
			s:        "",
			suffix:   ".txt",
			expected: "",
		},
		{
			name:     "Empty suffix",
			s:        "filename.txt",
			suffix:   "",
			expected: "filename.txt",
		},
		{
			name:     "Suffix equals entire string",
			s:        "test",
			suffix:   "test",
			expected: "",
		},
		{
			name:     "Suffix longer than string",
			s:        "short",
			suffix:   "longer suffix",
			expected: "short",
		},
		{
			name:     "Overlapping suffix",
			s:        "banana",
			suffix:   "nana",
			expected: "ba",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := RemoveSuffix(tc.s, tc.suffix)
			if actual != tc.expected {
				t.Errorf("RemoveSuffix(%q, %q) = %q; expected %q", tc.s, tc.suffix, actual, tc.expected)
			}
		})
	}
}
