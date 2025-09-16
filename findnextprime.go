package piscine

func FindNextPrime(nb int) int {
	var b int
	//////////////////////
	if nb <= 0 || nb == 1 {
		return 0
	}
	isprime := true
	for a := 2; a*a <= nb; a++ {
		if nb%a == 0 {
			isprime = false
		}
	}
	if isprime == true {
		b = nb
	} else if isprime == false {
		b = nb + 1
	}
	//////////////////////
	for {
		isprime := true
		for a := 2; a*a <= b; a++ {
			if b%a == 0 {
				isprime = false
				continue
			}
		}
		if isprime {
			return b
		}
		b++
	}

}
