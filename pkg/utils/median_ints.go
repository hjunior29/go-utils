package utils

import (
	"errors"
	"sort"
)

func MedianInts(values []int) (float64, error) {
	if len(values) == 0 {
		return 0, errors.New("empty input sequence")
	}

	copied := make([]int, len(values))
	copy(copied, values)
	sort.Ints(copied)

	n := len(copied)
	if n%2 == 1 {
		return float64(copied[n/2]), nil
	}

	mid1 := float64(copied[(n/2)-1])
	mid2 := float64(copied[n/2])
	return (mid1 + mid2) / 2.0, nil
}
