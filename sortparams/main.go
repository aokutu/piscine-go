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
			if r >= '0' && r <= '9' {
				z01.PrintRune(r)
				z01.PrintRune('\n')
			}
		}
	}

	for a := len(entry) - 1; a >= 0; a-- {
		for _, r := range entry[a] {
			if r >= 'A' && r <= 'Z' {
				z01.PrintRune(r)
				z01.PrintRune('\n')
			}
		}
	}

	for a := len(entry) - 1; a >= 0; a-- {
		for _, r := range entry[a] {
			if r >= 'a' && r <= 'z' {
				z01.PrintRune(r)
				z01.PrintRune('\n')
			}
		}
	}
}
