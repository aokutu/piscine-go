package piscine

func StrRev(s string) string {
	slen := len(s)
	newstring := ""

	for a := slen - 1; a >= 0; a-- {
		
		newstring = newstring + string(s[a])
	}
	return newstring
}
