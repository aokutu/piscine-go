package piscine

func IsSorted(f func(a, b int) int, a []int) bool {
	for x := 0; x < len(a)-1; x++ {
		if f(a[x], a[x+1]) > 0 { // a > b → not ascending
			return false
		}
	}
	return true
}
