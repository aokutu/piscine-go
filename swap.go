package main

import "fmt"

func main() {
	a := 1
	b := 0
	pa := &a
	pb := &b
	Swap(pa, pb)
}

func Swap(a *int, b *int) {
	x := *a
	y := *b

	a = &y
	b = &x

}
