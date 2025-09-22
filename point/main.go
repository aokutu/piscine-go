package main

import "github.com/01-edu/z01"



func main() {

	var b string "x = 42, y = 21"
	for _, w := range b {
		z01.PrintRune(w)
		
	}
	z01.PrintRune('\n')
}
