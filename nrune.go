package piscine

func NRune(s string, n int) rune {
	srune := []rune(s)
	if n < 0 {
		return 0
	} else if  n > len(srune) {
		return 0
	}
	return srune[n-1]
}
