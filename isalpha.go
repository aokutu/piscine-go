package piscine

func IsAlpha(s string) bool {
	isalpha := true
	for _, ch := range s {
		if !((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || || (ch >= '0' && ch <= '9')) {
			isalpha = false
			break
		}
	}
	return isalpha
}
