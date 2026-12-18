package utils

// IsSortedInts checks whether an integer sequence is nondecreasing.
func IsSortedInts(values []int) bool {
	if len(values) < 2 {
		return true
	}

	for i := 1; i < len(values); i++ {
		if values[i] < values[i-1] {
			return false
		}
	}

	return true
}
