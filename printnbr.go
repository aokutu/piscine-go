package piscine

import "github.com/01-edu/z01.PrintRune"

func PrintNbr(n int) {
	digits := []byte{}
	number := n
	for number > 0 {
		digit := byte(number%10) + '0'
		digits = append(digits, digit)

		number /= 10
	}

	for a, b := 0, len(digits)-1; a < b; a, b = a+1, b-1 {
		digits[a], digits[b] = digits[b], digits[a]
	}

	for _, ch2 := range digits {
		z01.PrintRune(string(ch2))
	}
}
