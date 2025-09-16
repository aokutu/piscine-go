package piscine

func IsLower(s string) bool {
	lowercase := true
	for _, ch := range s {
		if ch < 'a' || ch > 'b' {
			lowercase = false
			break
		}
	}
	return lowercase
}
