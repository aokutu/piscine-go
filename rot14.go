// Empty file
package piscine

func Rot14(s string) string {
 newstring :=""
  stringrune:=[]rune(s)
  for _,ch:= range stringrune {
    if ch >='A' &&  ch <= 'Z' {
      newchar := ((ch - 'A' + 14) % 26) + 'A'
      newstring =newstring +string(newchar)
      continue
    }

     if ch >='a' && ch <= 'z' {
       newchar := ((ch - 'a' + 14) % 26) + 'a'
      newstring =newstring +string(newchar)
       continue
    }

    newstring =newstring +string(ch)
    
  }

return newstring
}
