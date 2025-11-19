package main

import "github.com/01-edu/z01"

func main() {
	for q := 'z'; q >= 'a'; q-- {
		z01.PrintRune(q)
	}
	z01.PrintRune('\n')
}
