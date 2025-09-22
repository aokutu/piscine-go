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

// Print an integer without using fmt.Printf or any disallowed operations
func printInt(n int) {
	if n == 0 {
		z01.PrintRune('0')
		return
	}

	// Handle negative numbers
	if n < 0 {
		z01.PrintRune('-')
		n = -n
	}

	// Convert integer to string manually (handle digits)
	var digits [10]rune // Max 10 digits
	i := 0
	for n > 0 {
		digits[i] = rune(n%10) + '0'
		n /= 10
		i++
	}

	// Print digits in reverse order
	for j := i - 1; j >= 0; j-- {
		z01.PrintRune(digits[j])
	}
}

func main() {
	points := &point{}
	setPoint(points)

	// Print "x = "
	z01.PrintRune('x')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')

	// Print x value
	printInt(points.x)

	// Print ", y = "
	z01.PrintRune(',')
	z01.PrintRune(' ')
	z01.PrintRune('y')
	z01.PrintRune(' ')
	z01.PrintRune('=')
	z01.PrintRune(' ')

	// Print y value
	printInt(points.y)

	// Print newline
	z01.PrintRune('\n')
}
