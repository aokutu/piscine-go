package main

import "github.com/01-edu/z01"

type point struct {
	x int
	y int
}

func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

// Helper function to print an integer with z01
func printNumber(n int) {
	if n == 0 {
		z01.PrintRune('0')
		return
	}

	if n < 0 {
		z01.PrintRune('-')
		n = -n
	}

	// Manually handle digits without using append or slices
	var numDigits [10]rune // Array to store digits (max 10 digits for an integer)
	i := 0
	for n > 0 {
		numDigits[i] = rune(n%10) + '0'
		n /= 10
		i++
	}

	// Print digits in reverse order
	for j := i - 1; j >= 0; j-- {
		z01.PrintRune(numDigits[j])
	}
}

func main() {
	points := &point{}
	setPoint(points)

	// Reduce print calls for efficiency
	z01.PrintRune('x')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')
	printNumber(points.x)

	z01.PrintRune(',')
	z01.PrintRune(' ')

	z01.PrintRune('y')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')
	printNumber(points.y)

	z01.PrintRune('\n')
}
