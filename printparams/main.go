package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	data := []rune(os.Args[1:])
	data = data[2:]

	for _, ch := range data {
		z01.PrintRune(ch)
	}
	z01.PrintRune('\n')
}
