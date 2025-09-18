package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	data := os.Args[0]
	for _, ch := range data {
		z01.PrintRune(ch)
	}
}
