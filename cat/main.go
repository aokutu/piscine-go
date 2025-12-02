package main

import (
	"io"
	"os"
)

func main() {
	if len(os.Args) < 2 {

		_, err := io.Copy(os.Stdout, os.Stdin)
		if err != nil {
			os.Exit(1)
		}
		return
	}

	// Handle file arguments
	os.Args = append(os.Args[:0], os.Args[1:]...)
	for _, filename := range os.Args {
		content, err := os.ReadFile(filename)
		if err != nil {
			os.Stderr.Write([]byte("ERROR: " + err.Error() + "\n"))
			os.Exit(1)
		}
		os.Stdout.Write(content)
	}
}
