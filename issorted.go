package piscine

// IsSorted checks whether the slice s is sorted according to cmp
func IsSorted(s []int, cmp func(a, b int) int) bool {
	for i := 0; i < len(s)-1; i++ {
		if cmp(s[i], s[i+1]) > 0 {
			return false
		}
	}
	return true
}

// Sample comparison function: ascending order
func myCmp(a, b int) int {
	return a - b
}
