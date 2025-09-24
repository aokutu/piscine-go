// Empty file
package piscine

func SortWordArr(a []string) {


  	for i := 0; i < len(a)-1; i++ {
		// Inner loop for comparing adjacent elements
		for j := 0; j < len(a)-1-i; j++ {
			// If the current element is greater than the next one, swap them
			if a[j] > a[j+1] {
				a[j], a[j+1] = a[j+1], a[j]
			}
		}
	}

  
}
