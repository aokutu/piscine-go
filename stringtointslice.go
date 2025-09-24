package mpiscine

import "fmt"

func main() {
	fmt.Print(StringToIntSlice("ABC"))
}

func StringToIntSlice(str string) []int {
	var intvalue []int

	for _, ch := range str {
		intvalue = append(intvalue, int(ch))
	}
	return intvalue
}
