package piscine

func BasicJoin(elems []string) string {
	newstring := ""

	for a := 0; a <= len(elems)-1; a++ {
		newstring = newstring + elems[a]
	}
	return newstring
	
}