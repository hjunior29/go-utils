package utils

import (
	"testing"
)

func TestMedianIntsStandard(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected float64
		hasError bool
	}{
		{
			name:     "single element",
			input:    []int{42},
			expected: 42.0,
			hasError: false,
		},
		{
			name:     "odd number of elements",
			input:    []int{3, 1, 2},
			expected: 2.0,
			hasError: false,
		},
		{
			name:     "even number of elements",
			input:    []int{4, 1, 3, 2},
			expected: 2.5,
			hasError: false,
		},
		{
			name:     "negative numbers",
			input:    []int{-5, -1, -3},
			expected: -3.0,
			hasError: false,
		},
		{
			name:     "empty input",
			input:    []int{},
			expected: 0.0,
			hasError: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			original := make([]int, len(tc.input))
			copy(original, tc.input)

			got, err := MedianInts(tc.input)

			if tc.hasError && err == nil {
				t.Errorf("expected error but got nil")
			}
			if !tc.hasError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}

			if !tc.hasError && got != tc.expected {
				t.Errorf("expected %f, got %f", tc.expected, got)
			}

			if len(tc.input) != len(original) {
				t.Errorf("input length changed: got %d, expected %d", len(tc.input), len(original))
			} else {
				for i := range tc.input {
					if tc.input[i] != original[i] {
						t.Errorf("input was modified at index %d: got %d, expected %d", i, tc.input[i], original[i])
					}
				}
			}
		})
	}
}
