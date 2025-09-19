package piscine

func AppendRange(min, max int) []int {
	numbers := []int{}
///test
	if min >= max {
		return numbers
	}
	for a := min; a < max; a++ {
		numbers = append(numbers, a)
	}
	return numbers
}