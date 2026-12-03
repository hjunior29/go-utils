package utils

import (
	"testing"
)

func TestToCamelCaseTable(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Empty string",
			input:    "",
			expected: "",
		},
		{
			name:     "Single lowercase word",
			input:    "hello",
			expected: "hello",
		},
		{
			name:     "Two underscore separated words",
			input:    "hello_world",
			expected: "helloWorld",
		},
		{
			name:     "Multiple underscore separated words",
			input:    "foo_bar_baz",
			expected: "fooBarBaz",
		},
		{
			name:     "Leading underscores",
			input:    "__hello_world",
			expected: "helloWorld",
		},
		{
			name:     "Trailing underscores",
			input:    "hello_world__",
			expected: "helloWorld",
		},
		{
			name:     "Consecutive underscores",
			input:    "hello___world",
			expected: "helloWorld",
		},
		{
			name:     "Only underscores",
			input:    "____",
			expected: "",
		},
		{
			name:     "Mixed case input",
			input:    "HELLO_WORLD",
			expected: "hELLOWORLD",
		},
		{
			name:     "With numbers",
			input:    "item_1_id",
			expected: "item1Id",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := ToCamelCase(tc.input)
			if actual != tc.expected {
				t.Errorf("ToCamelCase(%q) = %q; expected %q", tc.input, actual, tc.expected)
			}
		})
	}
}
