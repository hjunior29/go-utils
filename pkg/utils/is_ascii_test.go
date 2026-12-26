package utils

import (
	"testing"
)

func TestIsAscii(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{
			name:     "empty string",
			input:    "",
			expected: true,
		},
		{
			name:     "standard ascii string",
			input:    "Hello, World! 123",
			expected: true,
		},
		{
			name:     "ascii control characters",
			input:    "\t\n\r",
			expected: true,
		},
		{
			name:     "unicode character at start",
			input:    "こんにちは",
			expected: false,
		},
		{
			name:     "unicode character at end",
			input:    "Hello 👋",
			expected: false,
		},
		{
			name:     "boundary non-ascii byte",
			input:    string([]byte{128}),
			expected: false,
		},
		{
			name:     "boundary max ascii byte",
			input:    string([]byte{127}),
			expected: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := IsAscii(tc.input)
			if actual != tc.expected {
				t.Errorf("IsAscii(%q) = %v; expected %v", tc.input, actual, tc.expected)
			}
		})
	}
}
