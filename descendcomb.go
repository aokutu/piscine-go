package piscine

import "github.com/01-edu/z01"

func main() {
	DescendComb()
}

func DescendComb() {
	for a := 99; a >= 10; a-- {
		for b := a - 1; b >= 10; b-- {
			printNumber(a)
			z01.PrintRune(' ')
			printNumber(b)

			if !(a == 11 && b == 10) {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
		}
	}
	z01.PrintRune('\n')
}

func printNumber(n int) {
	if n == 0 {
		z01.PrintRune('0')
		return
	}
	if n < 10 {
		z01.PrintRune(rune(n + '0'))
		return
	}
	// Two-digit number
	tens := n / 10
	ones := n % 10
	z01.PrintRune(rune(tens + '0'))
	z01.PrintRune(rune(ones + '0'))
}
