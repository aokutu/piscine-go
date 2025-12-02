package main

import (
	"os"
)

func main() {

	if len(os.Args) < 2 {
		os.Stdout.Write([]byte(" "))
	} else {
		filename := os.Args[1]
		os.Stdout.Write([]byte(filename))
		content, err := os.ReadFile(filename)
		if err != nil {
			panic(err)
		}
		os.Stdout.Write([]byte(content))
	}

}
