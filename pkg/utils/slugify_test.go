package utils

import (
	"testing"
)

func TestSlugify(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Standard sentence",
			input:    "Hello World!",
			expected: "hello-world",
		},
		{
			name:     "Already lowercase alphanumeric",
			input:    "golang101",
			expected: "golang101",
		},
		{
			name:     "Multiple spaces and symbols",
			input:    "   Foo  --- Bar... baz?! ",
			expected: "foo-bar-baz",
		},
		{
			name:     "Mixed case with numbers",
			input:    "API Version 2.0 Released",
			expected: "api-version-2-0-released",
		},
		{
			name:     "Empty string",
			input:    "",
			expected: "",
		},
		{
			name:     "Only special characters",
			input:    "@#$%^&*()",
			expected: "",
		},
		{
			name:     "Leading and trailing separators",
			input:    "---hello-world---",
			expected: "hello-world",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := Slugify(tc.input)
			if actual != tc.expected {
				t.Errorf("Slugify(%q) = %q, expected %q", tc.input, actual, tc.expected)
			}
		})
	}
}
