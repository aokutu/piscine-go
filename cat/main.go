package main

import "os"

func main() {
	if len(os.Args) < 2 {
		os.Stdout.Write([]byte(" "))
	} else {
		os.Args = append(os.Args[:0], os.Args[1:]...)
		for _, filename := range os.Args {
			content, err := os.ReadFile(filename)
			if err != nil {
				panic(err)
			}
			os.Stdout.Write(content)
		}
	}
}
