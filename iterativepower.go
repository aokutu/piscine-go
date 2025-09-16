package piscine

func IterativePower(nb int, power int) int {
	if power < 0 {
		return 0
	}
	if power == 0 {
		return 1
	}
	pow := 1
	for x := 1; x <= power; x++ {
		pow *= nb
	}
	return pow
}
