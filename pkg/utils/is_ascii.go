package utils

// IsAscii checks whether every character in the string is an ASCII character.
// An empty string is considered ASCII.
func IsAscii(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] > 127 {
			return false
		}
	}
	return true
}
