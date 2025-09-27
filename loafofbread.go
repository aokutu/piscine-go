// You can edit this code!
// Click here and start typing.
package piscine

func LoafOfBread(str string) string {
	newstring := ""
	for a := 0; a <= len(str)-1; a++ {
		if (str[a] >= 'a' && str[a] <= 'z') || (str[a] >= 'A' && str[a] <= 'Z') {
			if (a+1)%6 == 0 {
				newstring = newstring + " "
			} else {
				newstring = newstring + string(str[a])
			}
		}

		if  str[a] == ' ' {
			a = a + 1
		}
	}
	newstring = newstring + "\n"
	return newstring
}
