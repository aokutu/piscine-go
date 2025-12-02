package main

import "os"

func main() {
    if len(os.Args) < 2 {
        os.Stdout.Write([]byte(" "))
        return
    }
    
 
    os.Args = append(os.Args[:0], os.Args[1:]...)

    for _, filename := range os.Args {
        content, err := os.ReadFile(filename)
        if err != nil {
        
            errorMessage := []byte("ERROR: open " + filename + ": no such file or directory\n")
            if os.IsNotExist(err) {
                os.Stderr.Write(errorMessage)
            } else {
                fullErr := []byte("ERROR: open " + filename + ": " + err.Error() + "\n")
                os.Stderr.Write(fullErr)
            }
            os.Exit(1)
        }
        os.Stdout.Write(content)
    }
}
