<<<<<<< HEAD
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
=======
package piscine

func StrLen(s string) int {
x := []rune(s)
return len(x)
>>>>>>> c37505d11ff0a1a0bfbf225cab1f0bb2c974148d
}