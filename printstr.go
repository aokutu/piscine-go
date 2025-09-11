package piscine

import "github.com/01-edu/z01"

func main() {
	PrintStr("HELLO")
}

func PrintStr(s string) {
	s2 := []rune(s)
	for _, ch := range s2 {
		z01.PrintRune(ch)
	}
}
