// Empty file
package piscine 

func Split(s, sep string) []string {
var sl []string
var start int
var end  int
  for a:=0 ;a <= len(s) -1 ;a++ {
    if string(s[a]) == sep  && a < len(s) -1 {
      end =a-1
      sl =append(sl,s[start:end])
      start = a+1 
    }
  }
  return sl
}