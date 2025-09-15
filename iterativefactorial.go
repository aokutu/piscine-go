package piscine
////start
func IterativeFactorial(nb int) int {
	x := 1
	for i := nb; i >= 1; i-- {
		x = x * i
	}
	return x
}
