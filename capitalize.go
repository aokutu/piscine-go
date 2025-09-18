// Empty file
package piscine 

func Capitalize(s string) string {
	newstring := ""

	for i := 0; i < len(s); i++ {
		ch := s[i]

		if i == 0 {
			// Capitalize first letter if lowercase
			if ch >= 'a' && ch <= 'z' {
				newstring += string(ch - 32)
			} else {
				newstring += string(ch)
			}
		} else if (s[i-1] < 'A' || (s[i-1] > 'Z' && s[i-1] < 'a') || s[i-1] > 'z') && (ch >= 'a' && ch <= 'z') {
			// If previous char is not a letter, and current is lowercase → capitalize
			newstring += string(ch - 32)
		} else {
			// Otherwise, add as-is
			newstring += string(ch)
		}
	}

	return newstring
}