package piscine

func JumpOver(str string) string {
	newstring := ""
	for a := 0; a <= len(str)-1; a++ {

		if (a+1)%3 == 0 {
			newstring = newstring + string(str[a])

		}

	}
	return newstring
}
