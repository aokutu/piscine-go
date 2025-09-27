// Empty filep
package piscine

func Max(a []int) int {
//buble sort 
for b := 0; b < len(a)-1; b++ {
    for c := 0; c < len(a)-1-b; c++ {
        if a[c] > a[c+1] {
            a[c], a[c+1] = a[c+1], a[c]
        }
    }
}


  return a[len(a)-1]
}
