package utils

func PadRight(s string, length int, padChar rune) string {
	runeseq := []rune(s)
	if len(runeseq) >= length {
		return s
	}

	padCount := length - len(runeseq)
	result := make([]rune, 0, length)
	result = append(result, runeseq...)

	for i := 0; i < padCount; i++ {
		result = append(result, padChar)
	}

	return string(result)
}
