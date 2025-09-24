package piscine

// PrintNbrBase prints the integer n in the given base string base.
func PrintNbrBase(n int, base string) {
	// Check the validity of the base
	if !isValidBase(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	// If n is zero, print the first character of the base
	if n == 0 {
		z01.PrintRune(rune(base[0]))
		return
	}

	// Handle negative numbers
	if n < 0 {
		z01.PrintRune('-')
		n = -n
	}

	// Convert the number to the given base
	baseLen := len(base)
	result := []rune{}
	for n > 0 {
		result = append([]rune{rune(base[n%baseLen])}, result...)
		n = n / baseLen
	}

	// Print the result
	for _, r := range result {
		z01.PrintRune(r)
	}
}

// isValidBase checks if the base string is valid.
func isValidBase(base string) bool {
	// Check that base has at least 2 characters
	if len(base) < 2 {
		return false
	}

	// Check that base does not contain '+' or '-'
	for _, r := range base {
		if r == '+' || r == '-' {
			return false
		}
	}

	// Check that all characters in the base are unique
	charSet := make(map[rune]bool)
	for _, r := range base {
		if charSet[r] {
			return false
		}
		charSet[r] = true
	}

	return true
}
