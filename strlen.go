package main

import "fmt"

func main() {
	fmt.Print(StrLen("Ab"))	
}
func StrLen(s string) int {
 x := []rune(s)
  count := 1
  for i , _ := range x {

count += i
  }
return count
}