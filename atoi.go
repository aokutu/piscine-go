package piscine
func Atoi(s string) int {
 //srune :=[]rune(s)
  var n int
  for a :=0;a <=len(s)-1 ;a++{
    n =n *10 +int(s[a] - '0')
  }
  return n
  
}