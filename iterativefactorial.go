package piscine

func IterativeFactorial(nb int) int {
	x := nb
	for i := nb; i >= 1; i-- {
		x = x * i
	}
	return x
}
