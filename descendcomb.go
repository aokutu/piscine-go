package piscine

import "github.com/01-edu/z01"

func DescendComb() {
	first := true

	for a := 99; a >= 0; a-- {
		for b := 98; b >= 0; b-- {
			if a != b {
				if !first {
					z01.PrintRune(',')
					z01.PrintRune(' ')
				}
				z01.PrintRune(a)
				z01.PrintRune(' ')
				z01.PrintRune(b)
				first = false
			}
		}
	}
	z01.PrintRune('\n')
}
