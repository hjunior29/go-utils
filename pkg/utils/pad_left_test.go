package utils

import (
	"testing"
)

func TestPadLeftTable(t *testing.T) {
	tests := []struct {
		name     string
		s        string
		length   int
		padChar  rune
		expected string
	}{
		{
			name:     "normal padding",
			s:        "42",
			length:   5,
			padChar:  '0',
			expected: "00042",
		},
		{
			name:     "already longer",
			s:        "hello",
			length:   3,
			padChar:  ' ',
			expected: "hello",
		},
		{
			name:     "exact length",
			s:        "abc",
			length:   3,
			padChar:  'x',
			expected: "abc",
		},
		{
			name:     "empty string",
			s:        "",
			length:   4,
			padChar:  '-',
			expected: "----",
		},
		{
			name:     "unicode code points",
			s:        "\u4f60\u597d",
			length:   4,
			padChar:  '_',
			expected: "__\u4f60\u597d",
		},
		{
			name:     "zero target length",
			s:        "test",
			length:   0,
			padChar:  'x',
			expected: "test",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := PadLeft(tc.s, tc.length, tc.padChar)
			if actual != tc.expected {
				t.Errorf("PadLeft(%q, %d, %q) = %q; expected %q", tc.s, tc.length, tc.padChar, actual, tc.expected)
			}
		})
	}
}
