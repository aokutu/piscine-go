package main

import "github.com/01-edu/z01"

func main() {

	test("abcdefghijklmnopqrstuvwxyz")

}
func test(specimen string) {

	for _, a := range specimen {
		z01.PrintRune(a)
	}
	z01.PrintRune('\n')

}
