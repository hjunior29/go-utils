package utils

import (
	"testing"
)

func TestEscapeHtmlTable(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "EmptyString",
			input:    "",
			expected: "",
		},
		{
			name:     "NoSpecialCharacters",
			input:    "Hello World 123!",
			expected: "Hello World 123!",
		},
		{
			name:     "AllSpecialCharacters",
			input:    `&<>"'`,
			expected: "&amp;&lt;&gt;&quot;&#39;",
		},
		{
			name:     "MixedContent",
			input:    `<script>alert("XSS & more");</script>`,
			expected: "&lt;script&gt;alert(&quot;XSS &amp; more&quot;);&lt;/script&gt;",
		},
		{
			name:     "UnicodePreserved",
			input:    "Hello 👋 & <world>",
			expected: "Hello 👋 &amp; &lt;world&gt;",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := EscapeHtml(tc.input)
			if actual != tc.expected {
				t.Errorf("EscapeHtml(%q) = %q; expected %q", tc.input, actual, tc.expected)
			}
		})
	}
}
