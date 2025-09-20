package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	data := os.Args[1:]
	for _, ch := range data {
		for _, ch2 := range ch {
			z01.PrintRune(ch2)
		}
		z01.PrintRune('\n')
	}
}
git pull
