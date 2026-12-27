package utils

// DifferenceInts returns unique integers from the first sequence absent from the second, preserving order.
func DifferenceInts(a []int, b []int) []int {
	excludeSet := make(map[int]bool)
	for _, val := range b {
		excludeSet[val] = true
	}

	seen := make(map[int]bool)
	var result []int
	for _, val := range a {
		if !excludeSet[val] && !seen[val] {
			seen[val] = true
			result = append(result, val)
		}
	}

	return result
}
