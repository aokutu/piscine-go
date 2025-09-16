package piscine

func Sqrt(nb int) int {
	for a := 0; a*a <= nb; a++ {
		if a*a == nb {
			return a
			break
		}
	
	}
	return 0
}
