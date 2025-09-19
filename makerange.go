package piscine

func MakeRange(min, max int) map[int]int {
	numbers := make(map[int]int)
	if min > max {
		return numbers
	}
	for a := min; a < max; a++ {
		numbers[a] = a
	}

	return numbers
}
