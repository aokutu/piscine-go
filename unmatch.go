package piscine

func Unmatch(a []int) int {
	unpaired := make(map[int]bool)
	for _, nbr := range a {
		if unpaired[nbr] {
			delete(unpaired, nbr) // found a pair
		} else {
			unpaired[nbr] = true // mark as unpaired
		}
	}
	for key := range unpaired { // return the remaining unpaired number
		return key
	}
	return -1
}
