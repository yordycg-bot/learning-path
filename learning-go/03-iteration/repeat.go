package iteration

import "strings"

// Repeat returns character repeated repeatCount times.
// It returns an empty string if repeatCount is not positive.
func Repeat(character string, repeatCount int) string {
	if repeatCount <= 0 {
		return ""
	}
	var repeated strings.Builder
	for i := 0; i < repeatCount; i++ {
		repeated.WriteString(character)
	}
	return repeated.String()
}
