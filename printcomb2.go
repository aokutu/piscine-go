package piscine

import "github.com/01-edu/z01"

func printCombinations() {
	for i := 0; i <= 98; i++ {
		for j := i + 1; j <= 99; j++ {
			var d1 rune = rune('0' + i/10)
			var d2 rune = rune('0' + i%10)
			z01.PrintRune(d1)
			z01.PrintRune(d2)

			z01.PrintRune(' ')

			var d3 rune = rune('0' + j/10)
			var d4 rune = rune('0' + j%10)
			z01.PrintRune(d3)
			z01.PrintRune(d4)

			if i != 98 || j != 99 {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
		}
	}
	z01.PrintRune('\n')
}
