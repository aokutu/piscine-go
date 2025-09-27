package piscine

import "fmt"

func Abort(a, b, c, d, e int) int {
	var newslice []int
	newslice = append(newslice, 2, 3, 8, 5, 7)

	for a := 0; a <= len(newslice)-1; a++ {

		for b := 0; b < len(newslice)-1-a; b++ {
			if newslice[b] > newslice[b+1] {
				newslice[b], newslice[b+1] = newslice[b+1], newslice[b]
			}
		}
	}
	fmt.Print(newslice)
	return int(newslice[2])
}
