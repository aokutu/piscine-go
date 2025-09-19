package piscine

func MakeRange(min, max int) []int {
	var numbers []int
	if min > max {
		return numbers
	}
	for a := min; a < max; a++ {
		numbers[a] = a
	}

	return numbers
}
