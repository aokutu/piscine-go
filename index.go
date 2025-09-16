package piscine

func Index(s string, toFind string) int {
	if toFind == "" || s == "" || len(toFind) > len(s) {
		return 0
	}
	for a := 0; a <= len(s)-len(toFind); a++ {
		if s[a:a+len(toFind)] == toFind {
			return a
		}
	}
	return -1
}
