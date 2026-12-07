package stringutils

import "slices"

// Reverse переворачивает строку.
func Reverse(str string) string {
	runes := []rune(str)
	slices.Reverse(runes)

	return string(runes)
}
