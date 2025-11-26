// You can edit this code!
// Click here and start typing.
package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {

	parameters := os.Args[1:]

	for a := 1; a <= len(parameters)-1; a++ {
		printdata(parameters[a])
	}

}

func printdata(a string) {

	for _, ch := range a {
		z01.PrintRune(ch)
	}
	z01.PrintRune('\n')
}
