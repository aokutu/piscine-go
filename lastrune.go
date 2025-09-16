// Empty file
package piscine

func LastRune(s string) rune {
	srune := []rune(s)
	srunelen := len(srune)
	return srune[srunelen-1]
}
