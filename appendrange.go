package piscine

func AppendRange(min, max int) []int {
	var numbers []int
	if min >= max {
		return numbers
	}
	for a := min; a < max; a++ {
		numbers = append(numbers, a)
	}
	return numbers
}
