package piscine

func IsNumeric(s string) bool {
	isnumeric := true
	for _, ch := range s {
		if !(ch >= '0' && ch <= '9') {
			isnumeric = false
			break
		}
	}
	return isnumeric
}
