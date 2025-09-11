package piscine

func BasicAtoi(s string) int {
	var n int
	for _, ch := range s {
		n = n*10 + int(ch-'0')
		return n
	}
}

