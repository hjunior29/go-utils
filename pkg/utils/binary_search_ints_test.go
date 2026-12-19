package utils

import (
	"testing"
)

func TestBinarySearchIntsNormal(t *testing.T) {
	tests := []struct {
		name     string
		arr      []int
		target   int
		expected int
	}{
		{
			name:     "Empty slice",
			arr:      []int{},
			target:   5,
			expected: -1,
		},
		{
			name:     "Single element found",
			arr:      []int{5},
			target:   5,
			expected: 0,
		},
		{
			name:     "Single element not found",
			arr:      []int{5},
			target:   3,
			expected: -1,
		},
		{
			name:     "Multiple elements first occurrence",
			arr:      []int{1, 2, 4, 4, 4, 5, 6},
			target:   4,
			expected: 2,
		},
		{
			name:     "Target smaller than all elements",
			arr:      []int{2, 4, 6, 8},
			target:   1,
			expected: -1,
		},
		{
			name:     "Target larger than all elements",
			arr:      []int{2, 4, 6, 8},
			target:   9,
			expected: -1,
		},
		{
			name:     "Target at the very beginning",
			arr:      []int{3, 5, 7, 9},
			target:   3,
			expected: 0,
		},
		{
			name:     "Target at the very end",
			arr:      []int{3, 5, 7, 9},
			target:   9,
			expected: 3,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := BinarySearchInts(tc.arr, tc.target)
			if actual != tc.expected {
				t.Errorf("BinarySearchInts(%v, %d) = %d; expected %d", tc.arr, tc.target, actual, tc.expected)
			}
		})
	}
}
