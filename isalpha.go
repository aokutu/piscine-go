package piscine

func IsAlpha(s string) bool {
	isalpha := true
	for _, ch := range s {
		if !((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')) {
			isalpha = false
			break
		}
	}
	return isalpha
}
