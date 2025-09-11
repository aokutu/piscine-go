package piscine

import "github.com/01-edu/z01"

func printCombinations() {
	for i := 0; i <= 98; i++ {
		for j := i + 1; j <= 99; j++ {
			irune := []rune(i)
			z01.PrintRune(irune )
			z01.PrintRune(j)
			fmt.Printf("%02d %02d", i, j)
			if i != 98 || j != 99 {
				z01.PrintRune(',')
			}
		}
	}
	fmt.Println()
}
