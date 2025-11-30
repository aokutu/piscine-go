package main

import "github.com/01-edu/z01"

type point struct {
	x, y int
}

func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

func Itoa(nbr int) string {
	if nbr == 0 {
		return "0"
	}

	number := ""
	for nbr != 0 {
		digit := nbr % 10
		number = string(rune('0' + digit)) + number
		nbr /= 10
	}
	return number
}

func printString(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func main() {
	points := &point{}
	setPoint(points)

	// Print: x = 42, y = 21
	z01.PrintRune('x')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')
	printString(Itoa(points.x))
	z01.PrintRune(',')
	z01.PrintRune(' ')
	z01.PrintRune('y')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')
	printString(Itoa(points.y))
	z01.PrintRune('\n')
}
