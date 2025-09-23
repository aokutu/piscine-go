// piscine/foreach.go
package piscine

import "github.com/01-edu/z01"

func main(){
	
}

func ForEach(f func(int), a []int) {
	for _, v := range a {
		f(v)
	}
}

func PrintNbr(n int) {
	z01.PrintRune(n) // Print without newline
}
