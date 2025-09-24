package piscine

func DescendAppendRange(max, min int) []int {
	var result []int
	if min >= max {
		return result
	}
	for a := max; a > min; a-- {
		result = append(result, a)
	}
	return result
}
