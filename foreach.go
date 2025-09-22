// piscine/foreach.go
package piscine

import "fmt"

func ForEach(f func(int), a []int) {
	for _, v := range a {
		f(v)
	}
}

func PrintNbr(n int) {
	fmt.Print(n) // Print without newline
}
