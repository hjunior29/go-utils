package utils

import (
	"errors"
)

// MeanInts computes the floating-point arithmetic mean of a slice of integers.
// It returns an error if the input slice is empty.
func MeanInts(values []int) (float64, error) {
	if len(values) == 0 {
		return 0, errors.New("empty input sequence")
	}

	sum := 0
	for _, v := range values {
		sum += v
	}

	return float64(sum) / float64(len(values)), nil
}
