package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	data := os.Args[0]
	for i, ch := range data {
		if i > 1 {
			z01.PrintRune(ch)
		}
	}
}
