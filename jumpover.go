package piscine

func JumpOver(str string) string {
	if str == "" {
		return "\n"

	}

	if len(str) < 3 {
		return "\n"
	}
	newstring := ""
	for a := 0; a <= len(str)-1; a++ {
		if (a+1)%3 == 0 {
			newstring = newstring + string(str[a])
		}
	}
	return newstring + "\n"
}
