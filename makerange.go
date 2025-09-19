package main 

import "fmt"

func main(){
	fmt.Print(MakeRange(2,6))
}
func MakeRange(min, max int) map[int]int {
	numbers := make(map[int]int)
	
	for a:=min; a < max ; a++ {
		numbers[a] = a
	}
	
	return numbers
}
