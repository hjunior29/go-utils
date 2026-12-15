package utils

import (
	"testing"
)

func TestPadRight(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		length   int
		padChar  rune
		expected string
	}{
		{
			name:     "Pad shorter ASCII string",
			s:        "foo",
			length:   5,
			padChar:  '.',
			expected: "foo..",
		},
		{
			name:     "Length equal to string length",
			s:        "hello",
			length:   5,
			padChar:  'x',
			expected: "hello",
		},
		{
			name:     "Length less than string length (no truncation)",
			s:        "helloworld",
			length:   5,
			padChar:  'x',
			expected: "helloworld",
		},
		{
			name:     "Unicode code points handling",
			s:        "cafe",
			length:   6,
			padChar:  '\u0301',
			expected: "café́",
		},
		{
			name:     "Empty string input",
			s:        "",
			length:   3,
			padChar:  '0',
			expected: "000",
		},
		{
			name:     "Zero length requested",
			s:        "test",
			length:   0,
			padChar:  ' ',
			expected: "test",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := PadRight(tc.s, tc.length, tc.padChar)
			if actual != tc.expected {
				t.Errorf("expected %q, got %q", tc.expected, actual)
			}
		})
	}
}
