package piscine

func Atoi(s string) int {
	if s == "" {
		return 0
	}

	srune := []rune(s)
	sign := 1
	start := 0

	if srune[0] == '-' {
		sign = -1
		start = 1
	} else if srune[0] == '+' {
		sign = 1
		start = 1
	}

	if len(srune) == 1 && (srune[0] == '+' || srune[0] == '-') {
		// Just a sign with no digits
		return 0
	}

	var n int
	for i := start; i < len(srune); i++ {
		ch := srune[i]
		if ch < '0' || ch > '9' {
			return 0
		}
		n = n*10 + int(ch-'0')
	}

	return n * sign
}
