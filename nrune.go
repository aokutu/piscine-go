package piscine

func NRune(s string, n int) rune {
	srune := []rune(s)
	if n < 0 || n > len(srune) {
		return '0'
	}
	return srune[n-1]
}
