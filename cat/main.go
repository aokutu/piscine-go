package main

import (
	"os"
)

func main() {
	if len(os.Args) < 2 {
		os.Stdout.Write([]byte(" "))
	} else {


		os.Args = append(os.Args[:0],os.Args[0+1:] ...)

    for i,_ := range os.Args {

  filename := os.Args[i]
		content, err := os.ReadFile(filename)
		if err != nil {
			panic(err)
		}
		os.Stdout.Write([]byte(content)) 

	}

	}


		
	}

