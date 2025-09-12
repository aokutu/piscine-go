// Empty file
package piscine
func Atoi(s string) int {
  if s=="" {
    return 0
  }
  srune := []rune(s)

  if srune[0] =='-' && srune[1] =='-'{
    return 0
  }

   if srune[0] =='+' && srune[1] =='+'{
    return 0
  }
  var n int
  for _,ch :=range srune {
    if ch  >='a' && ch <='z'  || ch >='A' && ch <='Z' {
      return 0
    }

    if ch >='0' && ch <='9' {
       n = n*10 +int(ch - '0')
    }
  
    }

  return n
  }

