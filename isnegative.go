package piscine

import "github.com/01-edu/z01"

func isnegative(specimen int) {
	if specimen < 0 {
		z01.PrintRune('T')
	} else {
		z01.PrintRune('F')
	}
	z01.PrintRune('\n')
}
