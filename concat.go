package main

import "fmt"

func main() {
	fmt.Println(Concat("THEXEE", "EE"))
}

func Concat(str1 string, str2 string) string {
	str3 := str1 + str2
	return str3

}
