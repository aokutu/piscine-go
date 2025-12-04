package piscine

func LoafOfBread(str string) string {
	newstring := ""

	for _, ch := range str {
		if ch != ' ' {
			newstring = newstring + string(ch)
		}
	}

	newstring2 := ""
	for a := 0; a <= len(newstring)-1; a++ {

		if (1+a)%6 != 0 {
			newstring2 = newstring2 + string(newstring[a])
		} else {
			newstring2 = newstring2 + string(' ')
		}
	}
	newstring2 = newstring2 + string('\n')
	return newstring2

}
