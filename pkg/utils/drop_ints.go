package utils

import (
	"errors"
)

// DropInts returns all integers after the first N without changing the input.
// It returns an error if N is negative.
func DropInts(values []int, n int) ([]int, error) {
	if n < 0 {
		return nil, errors.New("n cannot be negative")
	}

	if values == nil {
		return nil, nil
	}

	if n >= len(values) {
		return []int{}, nil
	}

	result := make([]int, len(values)-n)
	copy(result, values[n:])

	return result, nil
}
