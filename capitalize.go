// Empty file
package piscine 

package piscine

func Capitalize(s string) string {
	newstring := ""

	for i := 0; i < len(s); i++ {
		ch := s[i]

		if i == 0 || !isAlphaNum(s[i-1]) {
			// First letter of word
			if ch >= 'a' && ch <= 'z' {
				newstring += string(ch - 32) // lowercase to uppercase
			} else {
				newstring += string(ch)
			}
		} else {
			// Not first letter of word — must be lowercased if it's uppercase
			if ch >= 'A' && ch <= 'Z' {
				newstring += string(ch + 32) // uppercase to lowercase
			} else {
				newstring += string(ch)
			}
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
