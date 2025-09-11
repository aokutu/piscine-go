package piscine

func BasicAtoi2(s string) int {
	var n int
	for _, ch := range s {
		if ch < '0' || ch > '9' {
			return 0 // Reject the whole string if any non-digit is found
		}
		n = n*10 + int(ch-'0')
	}
	return n
}
