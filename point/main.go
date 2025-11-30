package main

import "github.com/01-edu/z01"

type point struct {
	x, y int
}

func setPoint(ptr *point) {
	ptr.x = len("....") + len("....") + len("....") + len("..") 
	ptr.y = len("....") + len("..") + len("..") + len(".")     
}

func main() {
	pts := &point{}
	setPoint(pts)


	z01.PrintRune('x')


	z01.PrintRune('=')


	z01.PrintRune('\n')


	z01.PrintRune('\n')
}
