package piscine

func NRune(s string, n int) rune {
	srune := []rune(s)
	if n < 0 || n >= len(srune) {
		ch := '0'
		var r rune = ch
		return r
	}
	return srune[n-1]
}
