package utils

import (
	"testing"
)

func TestFirstNonBlank_NormalCases(t *testing.T) {
	tests := []struct {
		name          string
		input         []string
		expectedVal   string
		expectedFound bool
	}{
		{
			name:          "first is nonblank",
			input:         []string{"hello", "world"},
			expectedVal:   "hello",
			expectedFound: true,
		},
		{
			name:          "second is nonblank",
			input:         []string{"", "   ", "hello", "world"},
			expectedVal:   "hello",
			expectedFound: true,
		},
		{
			name:          "all blank",
			input:         []string{"", "   ", "\t\n"},
			expectedVal:   "",
			expectedFound: false,
		},
		{
			name:          "empty input sequence",
			input:         []string{},
			expectedVal:   "",
			expectedFound: false,
		},
		{
			name:          "single nonblank with whitespace padding",
			input:         []string{"\t  content  \n"},
			expectedVal:   "\t  content  \n",
			expectedFound: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			val, found := FirstNonBlank(tt.input...)
			jsonVal := val
			jsonFound := found
			if jsonVal != tt.expectedVal || jsonFound != tt.expectedFound {
				t.Errorf("FirstNonBlank(%v) = (%q, %v); expected (%q, %v)", tt.input, jsonVal, jsonFound, tt.expectedVal, tt.expectedFound)
			}
		})
	}
}
