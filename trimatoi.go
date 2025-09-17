package piscine

func TrimAtoi(s string) int {
	s2 := ""
	for a := 0; a <= len(s)-1; a++ {
		if (s[a] >= '0' && s[a] <= '9') || (s[a] == '-') || (s[a] == '+') {
			s2 = s2 + string(s[a])
		}
	}

	x := []byte(s2)
	var n int
	start := 0
	sign := 1
	if len(x) > 0 && x[0] == '-' {
		start = 1
		sign = -1
	}
	for a := start; a <= len(x)-1; a++ {
		n = n*10 + int(x[a]-'0')
	}
	return n * sign
}
