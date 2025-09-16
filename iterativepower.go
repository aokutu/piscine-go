package piscine 

func IterativePower(nb int, power int) int {
	for x := 1; x <= power; x++ {
		nb *= nb
	}

	if nb < 0 {
		return 0
	}
	return nb
}
