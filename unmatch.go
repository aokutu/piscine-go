package piscine

func Unmatch(a []int) int {
	check := make(map[int]int)
	for _, nbr := range a {
		check[nbr]++
	}
	output := -1
	for key, nbr2 := range check {
		if nbr2 == 1 {
			output = key
		}
	}
	return output
}
