package piscine

package piscine

func LoafOfBread(str string) string {
	newstring := ""
	for _, ch := range str {
		if ch != ' ' {
			newstring = newstring + string(ch)
		}
	}
	if len(newstring) < 5 {
		return "Invalid Output\n"
	}
	newstring2 := ""
	count := 0
	for a := 0; a <= len(newstring)-1; a++ {
		if (1+a)%6 != 0 {
			newstring2 = newstring2 + string(newstring[a])
			count++
		} else {

		}
		if count == 5 {
			newstring2 = newstring2 + " "
			count = 0
		}
	}
	newstring2 = newstring2 + "\n"
	return newstring2
}
