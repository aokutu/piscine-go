// Empty file
package  piscine

func Max(a []int) int {

  max:=0 
  for x:=0 ;x<=len(a) -1 ; x++{
    if a[x] >= max{
      max = a[x] 
    }
  }

  return  max 
}