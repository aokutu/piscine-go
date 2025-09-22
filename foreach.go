// piscine/foreach.go
package piscine

func ForEach(f func(int), a []int) {
	for _, v := range a {
		f(v)
	}
}

func PrintNbr(n int) {
	z01.PrintRune(n) // Print without newline
}
