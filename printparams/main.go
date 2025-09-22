package main

import (
	"unicode"

	"github.com/01-edu/z01"
)

func main() {
	PrintMemory([10]byte{'h', 'e', 'l', 'l', 'o', 16, 21, '*'})
}

func PrintMemory(arr [10]byte) {
	// Print hex values in chunks of 4 bytes per line
	for i := 0; i < 10; i++ {
		printHexByte(arr[i])
		if (i+1)%4 == 0 || i == 9 {
			z01.PrintRune('\n')
		} else {
			z01.PrintRune(' ')
		}
	}

	// Print characters: printable ones or '.' otherwise
	for i := 0; i < 10; i++ {
		r := rune(arr[i])
		if unicode.IsPrint(r) {
			z01.PrintRune(r)
		} else {
			z01.PrintRune('.')
		}
	}
	z01.PrintRune('\n')
}

// Helper: print a byte as two hex digits
func printHexByte(b byte) {
	high := b / 16
	low := b % 16
	printHexDigit(int(high))
	printHexDigit(int(low))
}

// Helper: print one hex digit (0–f)
func printHexDigit(n int) {
	var r rune
	if n < 10 {
		r = rune('0' + n)
	} else {
		r = rune('a' + (n - 10))
	}
	z01.PrintRune(r)
}
