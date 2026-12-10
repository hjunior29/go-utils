package utils

func LevenshteinDistance(s1, s2 string) int {
	runelike1 := []rune(s1)
	runelike2 := []rune(s2)
	len1 := len(runelike1)
	len2 := len(runelike2)
	if len1 == 0 {
		return len2
	}
	if len2 == 0 {
		return len1
	}
	prevRow := make([]int, len2+1)
	currRow := make([]int, len2+1)
	for j := 0; j <= len2; j++ {
		prevRow[j] = j
	}
	for i := 1; i <= len1; i++ {
		currRow[0] = i
		for j := 1; j <= len2; j++ {
			cost := 0
			if runelike1[i-1] != runelike2[j-1] {
				cost = 1
			}
			deletion := prevRow[j] + 1
			insertion := currRow[j-1] + 1
			substitution := prevRow[j-1] + cost
			min := deletion
			if insertion < min {
				min = insertion
			}
			if substitution < min {
				min = substitution
			}
			currRow[j] = min
		}
		copy(prevRow, currRow)
	}
	return prevRow[len2]
}
