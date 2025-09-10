package main

import "github.com/01-edu/z01"

func main() {
	alphabets := "zyxwvutsrqponmlkjihgfedcba"

	for _, a := range alphabets {
		z01.PrintRune(a)
	}
	z01.PrintRune('\n')
}

