package piscine

func AlphaCount(s string) int {
	count := 0
	for _, ch := range s {
		if ch >= 'A' && ch <= 'Z' {
			count++
		}

		if ch >= 'a' && ch <= 'z' {
			count++
		}
	}
	return count
}

