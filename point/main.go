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

func main() {
	points := &point{}
	setPoint(points)

	// Print "x = "
	z01.PrintRune('x')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')

	// Manually handle printing x without rune or fmt
	// Convert the number to its character representation
	if points.x == 0 {
		z01.PrintRune('0')
	} else {
		if points.x < 0 {
			z01.PrintRune('-')
			points.x = -points.x
		}

		// Handle digits manually
		num := points.x
		digits := [10]rune{}
		i := 0
		for num > 0 {
			digits[i] = rune(num%10) + '0' // Convert the number to a character
			num /= 10
			i++
		}

		// Print digits in reverse order
		for j := i - 1; j >= 0; j-- {
			z01.PrintRune(digits[j])
		}
	}

	// Print ", y = "
	z01.PrintRune(',')
	z01.PrintRune(' ')
	z01.PrintRune('y')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')

	// Manually handle printing y without rune or fmt
	// Convert the number to its character representation
	if points.y == 0 {
		z01.PrintRune('0')
	} else {
		if points.y < 0 {
			z01.PrintRune('-')
			points.y = -points.y
		}

		// Handle digits manually
		num := points.y
		digits := [10]rune{}
		i := 0
		for num > 0 {
			digits[i] = rune(num%10) + '0' // Convert the number to a character
			num /= 10
			i++
		}

		// Print digits in reverse order
		for j := i - 1; j >= 0; j-- {
			z01.PrintRune(digits[j])
		}
	}

	// Print newline
	z01.PrintRune('\n')
}
