package main

import "github.com/01-edu/z01"

func main() {
	alphabets := "abcdefghijklmnopqrstuvwxyz"

	for _, a := range alphabets {
		z01.PrintRune(a)
	}
	z01.PrintRune('\n')
}
