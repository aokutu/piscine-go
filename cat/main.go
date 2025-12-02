package main

import "os"

func main() {
	if len(os.Args) < 2 {
		return
	}

	os.Args = append(os.Args[:0], os.Args[1:]...)

	for _, filename := range os.Args {
		content, err := os.ReadFile(filename)
		if err != nil {
			// Use only the error message without duplicating prefix
			os.Stderr.Write([]byte("ERROR: " + err.Error() + "\n"))
			os.Exit(1)
		}
		os.Stdout.Write(content)
	}
}
