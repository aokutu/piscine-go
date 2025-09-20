package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	data := os.Args[1:]
	var entry []string
	for _, ch := range data {
		entry = append(entry, string(ch))
	}

	for a := len(entry) - 1; a >= 0; a-- {

		for _, r := range entry[a] {
			z01.PrintRune(string(r))
		}
		z01.PrintRune('\n')
	}
}
