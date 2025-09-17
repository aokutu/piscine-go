package piscine

func ToUpper(s string) string {
	var newstring string
	for _, ch := range s {
		if ch >= 'a' && ch <= 'z' {

			newstring = newstring + string(ch-32)
		} else {
			newstring = newstring + string(ch)
		}

	}
	return newstring
}
