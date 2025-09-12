// Empty file
package piscine
func Atoi(s string) int {
  if s=="" {
    return 0
  }
  srune := []rune(s)

  if len(srune) >= 2 &&  srune[0] =='-' && srune[1] =='-'{
    return 0
  }
sign :=1
  if   len(srune) >= 2 && srune[0] =='-' && srune[1] >='0'  && srune[1] <='9'   {
    sign = -1
   
  } else if  len(srune) >= 2 &&  srune[0] =='+' && srune[1] >='0' && srune[1] <='9'   {
    sign = 1
   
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

  return n * sign
  }

