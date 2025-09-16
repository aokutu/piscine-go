package piscine

func Index(s string, toFind string) int {

	for a := 0; a <= len(s)-1; a++ {
		if string(s[a]) == toFind {
			return a
		}

	}
	return -1
}
