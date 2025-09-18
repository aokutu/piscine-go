// Empty file
package piscine 

func Capitalize(s string) string {
	newstring := ""

	for i := 0; i < len(s); i++ {
			//isLower := s[i] >= 'a' && s[i] <= 'z'
			//	isUpper := s[i] >= 'A' && s[i] <= 'A'
		if i == 0 {
			// Capitalize first letter if lowercase
			if s[i] >= 'a' && s[i] <= 'z' {
				newstring += string(s[i] - 32)
			} else {
				newstring += string(s[i])
			}
		} else if ( (!(s[i-1] >= 'a' && s[i-1] <= 'z' )  || !(s[i-1] >= 'A' && s[i-1] <= 'z' ) ) && (s[i] >= 'a' && s[i] <= 'z')) {
			// Capitalize letter after space
			newstring += string(s[i] - 32)
		} else {
			// Add character as is
			newstring += string(s[i])
		}
	}

	return newstring
}