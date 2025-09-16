package piscine

func IterativePower(nb int, power int) int {
	if power <= 0 {
		return 1
	}

	if nb <= 0 {
		return 0
	}
	pow := 1
	for x := 1; x <= power; x++ {
		pow *= nb
	}
	return pow
}
