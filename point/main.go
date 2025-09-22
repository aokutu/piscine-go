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

	// Reduce PrintRune calls by grouping outputs
	// Print "x = "
	z01.PrintRune('x')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')

	// Print the x value manually (handle digits without rune and append)
	if points.x == 0 {
		z01.PrintRune('0')
	} else {
		// Handle negative values manually
		if points.x < 0 {
			z01.PrintRune('-')
			points.x = -points.x
		}

		// Handle each digit without using append or rune conversion
		numDigits := [10]byte{} // Array to store digits (max 10 digits)
		i := 0
		for points.x > 0 {
			numDigits[i] = byte(points.x % 10) + '0' // Store digits as bytes (ASCII)
			points.x /= 10
			i++
		}

		// Print digits in reverse order
		for j := i - 1; j >= 0; j-- {
			z01.PrintRune(rune(numDigits[j]))
		}
	}

	// Print ", y = "
	z01.PrintRune(',')
	z01.PrintRune(' ')
	z01.PrintRune('y')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')

	// Print the y value manually (same logic as for x)
	if points.y == 0 {
		z01.PrintRune('0')
	} else {
		// Handle negative values manually
		if points.y < 0 {
			z01.PrintRune('-')
			points.y = -points.y
		}

		// Handle each digit without using append or rune conversion
		numDigits := [10]byte{} // Array to store digits (max 10 digits)
		i := 0
		for points.y > 0 {
			numDigits[i] = byte(points.y % 10) + '0' // Store digits as bytes (ASCII)
			points.y /= 10
			i++
		}

		// Print digits in reverse order
		for j := i - 1; j >= 0; j-- {
			z01.PrintRune(rune(numDigits[j]))
		}
	}

	// Print newline
	z01.PrintRune('\n')
}
