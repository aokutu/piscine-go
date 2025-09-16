package piscine

func IsUpper(s string) bool {
	uppercas := true
	for _, ch := range s {

		if ch < 'A' || ch > 'Z' {
			uppercas = false
			break
		}
	}
	return uppercas
}
