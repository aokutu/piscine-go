package piscine

func MakeRange(min, max int) []int {
	var number []int
	if min >= max {
		return number
	}
	size := max - min
	numbers := make([]int, size)
	for a := min; a < max; a++ {
		numbers[a-min] = a
	}

	return numbers
}
