package piscine

import "github.com/01-edu/z01"

func PrintNbrInOrder(n int) {
	nslice := []int{}
    if n == 0 {
		nslice =append(nslice,0)
	}
	for n > 0 {
		nslice = append(nslice, n%10)
		n /= 10
	}

	for a := 0; a <= len(nslice)-1; a++ {
		for b := 0; b < len(nslice)-1-a; b++ {
			if nslice[b] > nslice[b+1] {
				nslice[b], nslice[b+1] = nslice[b+1], nslice[b]
			}
		}
	}
	for _, ch := range nslice {
		z01.PrintRune(rune(ch + '0'))
	}
}
