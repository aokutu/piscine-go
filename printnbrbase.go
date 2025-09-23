package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(n int, base string) {
	if !isValidBase(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	baseLen := len(base)

	// Handle negative numbers
	if n < 0 {
		z01.PrintRune('-')
		n = -n
	}

	// Convert number to digits in the given base
	var digits []int
	if n == 0 {
		digits = append(digits, 0)
	} else {
		for n > 0 {
			digits = append(digits, n%baseLen)
			n /= baseLen
		}
	}

	// Print digits in reverse order
	for i := len(digits) - 1; i >= 0; i-- {
		z01.PrintRune(rune(base[digits[i]]))
	}
}

// Validates base according to rules
func isValidBase(base string) bool {
	if len(base) < 2 {
		return false
	}
	seen := make(map[rune]bool)
	for _, r := range base {
		if r == '+' || r == '-' || seen[r] {
			return false
		}
		seen[r] = true
	}
	return true
}
