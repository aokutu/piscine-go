package piscine

func RecursiveFactorial(nb int) int {

	if nb > 20 || nb < 0 {
		return 0
	}
	if nb == 0 {
		return 0
	} else if nb != 0 {

		x := 1
		for i := nb; i >= 1; i-- {
			x = x * i
		}
		return x

	}

	return RecursiveFactorial(nb - 1)
}
