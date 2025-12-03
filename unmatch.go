package piscine

func Unmatch(a []int) int {
	check := make(map[int]int)

	for _, nbr := range a {
		check[nbr]++
	}

	for key, nbr2 := range check {

		if nbr2 == 1 {
			return key
		}
	}
	return -1
}
