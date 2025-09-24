// Empty file
package piscine

func Rot14(s string) string {
 newstring :=""
  stringrune:=[]rune(s)
  for _,ch:= range stringrune {
    if ch >='a' || ch  <='z' {
      
      newstring =newstring + string('a' + (ch - 'a' + 14) % 26)
    }

    if ch >='A' || ch  <='Z' {
      
      newstring =newstring + string('A' + (ch - 'A' + 14) % 26)
    }
    
  }

return newstring
}
