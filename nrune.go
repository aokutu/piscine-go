package piscine

func NRune(s string, n int) rune {
	if n < 0 || n >= len(srune)  {
		ch := '0'
		var r rune = ch
		return r
	}
	srune := []rune(s)
	return srune[n+1]
}
