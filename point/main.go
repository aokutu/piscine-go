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

	// Directly outputting the string using z01.PrintRune
	z01.PrintRune('x')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')

	// Handle x manually without using rune or fmt
	// We need to output the digits of x directly
	if points.x == 0 {
		z01.PrintRune('0')
	} else {
		// Handle negative numbers manually
		if points.x < 0 {
			z01.PrintRune('-')
			points.x = -points.x
		}

		// Print digits
		// Start with the most significant digit
		num := points.x
		digits := []int{}
		for num > 0 {
			digits = append([]int{num % 10}, digits...) // Prepend the digit
			num /= 10
		}

		// Print all digits
		for _, digit := range digits {
			z01.PrintRune('0' + rune(digit)) // Convert digit to character
		}
	}

	// Print ", y = "
	z01.PrintRune(',')
	z01.PrintRune(' ')
	z01.PrintRune('y')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')

	// Handle y manually without using rune or fmt
	// We need to output the digits of y directly
	if points.y == 0 {
		z01.PrintRune('0')
	} else {
		// Handle negative numbers manually
		if points.y < 0 {
			z01.PrintRune('-')
			points.y = -points.y
		}

		// Print digits
		num := points.y
		digits := []int{}
		for num > 0 {
			digits = append([]int{num % 10}, digits...) // Prepend the digit
			num /= 10
		}

		// Print all digits
		for _, digit := range digits {
			z01.PrintRune('0' + rune(digit)) // Convert digit to character
		}
	}

	// Finally, print newline
	z01.PrintRune('\n')
}
