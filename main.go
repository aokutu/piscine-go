package main

import "github.com/01-edu/z01"

func main() {
	for q := '0'; q <= '9'; q++ {
		z01.PrintRune(q)
	}
	z01.PrintRune('\n')
}
