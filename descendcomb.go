package piscine

import (
	"github.com/01-edu/z01"
)

func main() {
	DescendComb()
}

func DescendComb() {
	first := true
	for x := 99; x >= 0; x-- {
		for y := x - 1; y >= 0; y-- {
			if !first {
				z01.PrintRune(',')
				z01.PrintRune(' ')
			}
			printNumber(itoa(x))
			z01.PrintRune(' ')
			printNumber(itoa(y))
			first = false
		}
	}
	z01.PrintRune('\n') // optional newline at the end
}

// prints each character of the string as a rune
func printNumber(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func itoa(a int) string {
	if a == 0 {
		return "00"
	}

	digit := 0
	var number string
	for a != 0 {
		digit = a % 10
		number = string(rune('0'+digit)) + number
		a /= 10
	}

	if len(number) == 1 {
		number = "0" + number
	}

	return number
}
