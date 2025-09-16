package piscine
//test
func NRune(s string, n int) rune {
	if s == "" {
		ch := '0'
		var r rune = ch
		return r
	}

	srune := []rune(s)
	return srune[n]

}
