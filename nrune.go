package piscine

func NRune(s string, n int) rune {
	srune := []rune(s)
	if n < 0 || n >= len(srune) {
		ch := '0'
		var r rune = ch
		return r
	}
	fmt.Println(string(srune[n-1]))
	return srune[n+1]
}
