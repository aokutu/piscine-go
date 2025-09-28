package piscine

import "fmt"

func ShoppingSummaryCounter(str string) map[string]int {
	result := make(map[string]int)
	separatorlen := len(separator)
	fmt.Print(separatorlen)
	start := 0
	var newslice []string

	for a := 0; a <= len(str)-1; a++ {
		if str[a:a+separatorlen] == separator {
			newslice = append(newslice, str[start:a])
			start = a + separatorlen
			a = start - 1
		}
	}
	newslice = append(newslice, str[start:])
	for b := 0; b <= len(newslice)-1; b++ {
		result[string(newslice[b])]++
	}
	return result
}
