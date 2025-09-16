package piscine

func IsPrime(nb int) bool {
	if nb <= 0 || nb == 1 {
		return false
	}
	isprime := true
	for a := 2; a*a <= nb; a++ {
		if nb%a == 0 {
			isprime = false
		}
	}
	return isprime
}
