package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	// Open the file
	
	file, err := os.Open("main.go") // Replace with your file name
	if err != nil {
		fmt.Println("File name missing:", err)
		return
	}
	defer file.Close()

	// Read the content of the file
	content, err := io.ReadAll(file)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	// Print the content to the terminal
	fmt.Println(string(content))
}

func readfile() {
	
}
