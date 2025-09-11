package piscine

func BasicAtoi2(s string) int {
	var n int
	for _, ch := range s {
		if ch <= '0' && ch >= '9' {
			return 0
		}
		n = n*10 + int(ch-'0')
	}
	return n
}
