package main

import "fmt"

func main() {
	fmt.Println(Index("Salut!", "alu"))
}

func Index(s string, toFind string) int {
	if toFind == "" || s == "" || len(toFind) > len(s) {
		return -1
	}
	for a := 0; a <= len(s)-len(toFind); a++ {
		if s[a:a+len(toFind)] == toFind {
			return a
		}
		//fmt.Println(toFind)
	}
	return -1
}
