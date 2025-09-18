package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	data := os.Args[0]
	for a := 0; a <= len(data)-1; a++ {
		z01.PrintRune(os.Args[a])
	}
}
