package utils

import (
	"reflect"
	"testing"
)

func TestDifferenceIntsNormal(t *testing.T) {
	tests := []struct {
		name     string
		a        []int
		b        []int
		expected []int
	}{
		{
			name:     "basic difference with duplicates",
			a:        []int{1, 2, 2, 3, 4, 5},
			b:        []int{2, 4},
			expected: []int{1, 3, 5},
		},
		{
			name:     "all elements absent",
			a:        []int{1, 2, 3},
			b:        []int{4, 5, 6},
			expected: []int{1, 2, 3},
		},
		{
			name:     "all elements present",
			a:        []int{1, 2, 3},
			b:        []int{1, 2, 3, 4},
			expected: nil,
		},
		{
			name:     "empty first sequence",
			a:        []int{},
			b:        []int{1, 2, 3},
			expected: nil,
		},
		{
			name:     "empty second sequence",
			a:        []int{1, 2, 2, 3},
			b:        []int{},
			expected: []int{1, 2, 3},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := DifferenceInts(tc.a, tc.b)
			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("DifferenceInts(%v, %v) = %v; expected %v", tc.a, tc.b, actual, tc.expected)
			}
		})
	}
}
