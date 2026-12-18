package utils

import (
	"testing"
)

func TestIsSortedInts(t *testing.T) {
	tests := []struct {
		name     string
		values   []int
		expected bool
	}{
		{
			name:     "empty slice",
			values:   []int{},
			expected: true,
		},
		{
			name:     "single element",
			values:   []int{42},
			expected: true,
		},
		{
			name:     "strictly increasing",
			values:   []int{1, 2, 3, 4, 5},
			expected: true,
		},
		{
			name:     "nondecreasing with duplicates",
			values:   []int{1, 2, 2, 3, 4, 4, 5},
			expected: true,
		},
		{
			name:     "all identical elements",
			values:   []int{7, 7, 7, 7},
			expected: true,
		},
		{
			name:     "strictly decreasing",
			values:   []int{5, 4, 3, 2, 1},
			expected: false,
		},
		{
			name:     "unsorted sequence",
			values:   []int{1, 3, 2, 4},
			expected: false,
		},
		{
			name:     "drop at the end",
			values:   []int{1, 2, 3, 0},
			expected: false,
		},
		{
			name:     "drop at the beginning",
			values:   []int{5, 1, 2, 3},
			expected: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := IsSortedInts(tc.values)
			if actual != tc.expected {
				t.Errorf("IsSortedInts(%v) = %v; expected %v", tc.values, actual, tc.expected)
			}
		})
	}
}
