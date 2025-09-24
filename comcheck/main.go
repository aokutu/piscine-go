package main

import (
	"fmt"
	"os"
)

func main() {
	data := os.Args[1:]
	for a := 0; a <= len(data)-1; a++ {
		if data[a] == "01" || data[a] == "galaxy" || data[a] == "galaxy 01" {
			fmt.Println("Alert!!!")
			continue
		}
	}
}
