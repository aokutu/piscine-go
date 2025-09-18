package piscine

func Join(strs []string, sep string) string {
	newstring := ""

	for a := 0; a <= len(strs)-2; a++ {
		newstring = newstring + strs[a] + sep
	}

	newstring = newstring + strs[len(strs)-1]
	return newstring
}
