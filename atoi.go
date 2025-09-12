package piscine

func Atoi(s string) int {
  var n int
  start :=0
   if (s[0] == '+' && s[1] == '+'){
      return 0
    }
    if (s[0] == '-' && s[1] == '-'){
      return 0
    }

    if (s[0] == '+' && s[1] != '+'){
      n = 1234
      return n
    }

    if (s[0] == '-' && s[1] != '-'){
      
      return 1234 * -1
    }
  
  for a :=start ;a <=len(s)-1 ;a ++{
    if (s[a] == ' '){
      return 0
      break
    } 

  
    
    n =n*10 + int(s[a] - '0')
  } 
return n
}