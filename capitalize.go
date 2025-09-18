// Empty file
package piscine 

func Capitalize(s string) string {
	newstring := ""

	for i := 0; i < len(s); i++ {
		ch := s[i]

		if i == 0 {
			// Capitalize first letter
			if ch >= 'a' && ch <= 'z' {
				newstring += string(ch - 32)
			} else {
				newstring += string(ch)
			}
		} else if !isAlphaNum(s[i-1]) && ch >= 'a' && ch <= 'z' {
			// If previous is not a letter or digit, and current is lowercase
			newstring += string(ch - 32)
		} else {
			newstring += string(ch)
		}
	}

	return newstring
}

// Helper function to check if a character is a letter or digit
func isAlphaNum(c byte) bool {
	return (c >= 'a' && c <= 'z') ||
		(c >= 'A' && c <= 'Z') ||
		(c >= '0' && c <= '9')
}
