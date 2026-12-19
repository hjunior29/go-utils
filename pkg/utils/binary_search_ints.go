package utils

// BinarySearchInts returns the index of the first occurrence in a sorted integer sequence, or -1.
func BinarySearchInts(arr []int, target int) int {
	low := 0
	high := len(arr) - 1
	result := -1

	for low <= high {
		mid := low + (high-low)/2
		if arr[mid] == target {
			result = mid
			high = mid - 1
		} else if arr[mid] < target {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}

	return result
}
