package piscine

func MakeRange(min, max int) []int {
	if min > max {
		return nil
	}
	size := max - min
	numbers := make([]int, size)
	for a := min; a < max; a++ {
		numbers[a-min] = a
	}

	return numbers
}
