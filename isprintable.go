package piscine

func IsPrintable(s string) bool {
	isprintable := true
	srune := []rune(s)
	for _, ch := range srune {
		if !(ch >= 32 && ch <= 126) {
			isprintable = false
			break
		}
	}
	return isprintable
}
