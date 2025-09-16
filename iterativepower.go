package piscine

func IterativePower(nb int, power int) int {
	if power <= 0 {
		return 0
	}
	for x := 1; x <= power; x++ {
		nb *= nb
	}

	return nb
}
