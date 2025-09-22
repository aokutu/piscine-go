package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	filename := os.Args[1:]
	if len(os.Args) < 2 {
		fmt.Println("File name missing")
		return
	}

	if len(os.Args) > 2 {
		fmt.Println("Too many arguments")
		return
	}

	filex := os.Args[1]
	file, err := os.Open(filex) // Replace with your file name
	if err != nil {
		fmt.Println("File name missing")
		return
	}
	defer file.Close()

	// Read the content of the file
	content, err := io.ReadAll(file)
	if err != nil {
		fmt.Println("Error reading file")
		return
	}

	// Print the content to the terminal
	fmt.Println(string(content))
}

func readfile() {
}
