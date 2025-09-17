package piscine

func TrimAtoi(s string) int {
	x := []byte(num)
	var n int
	start := 0
	sign := 1
	if x[0] == '-' {
		start = 1
		sign = -1
	}

	for a := start; a <= len(x)-1; a++ {
		n = n*10 + int(x[a]-'0')
	}
	return n * sign

}
