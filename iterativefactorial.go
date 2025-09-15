package piscine

func IterativeFactorial(nb int) int {
	if nb > 20 || nb < 0 {
		return 0
	}
	x := 1
	for i := nb; i >= 1; i-- {
		x = x * i
	}
	return x
}
