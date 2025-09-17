package piscine

func ToLower(s string) string {
	newstr := ""
	for _, ch := range s {
		if ch >= 'A' && ch <= 'Z' {
			newstr = newstr + string(ch+32)
		} else if !(ch >= 'A' && ch <= 'Z') {
			newstr = newstr + string(ch)
		} 
		
	}
	return newstr
}
