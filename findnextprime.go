package piscine

func FindNextPrime(nb int) int {
	var b int
	//////////////////////
	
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

	if b <= 0 || b == 1 {
		return 0
	}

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
