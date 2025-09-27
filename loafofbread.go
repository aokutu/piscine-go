// You can edit this code!
// Click here and start typing.
package piscine

fpackage piscine

func LoafOfBread(str string) string {
	// Step 1: Filter letters only
	letters := ""
	for i := 0; i < len(str); i++ {
		if (str[i] >= 'a' && str[i] <= 'z') || (str[i] >= 'A' && str[i] <= 'Z') {
			letters += string(str[i])
		}
	}

	// Step 2: Build result with space after every 5 letters
	result := ""
	count := 0
	for i := 0; i < len(letters); i++ {
		result += string(letters[i])
		count++
		if count == 5 {
			// Add space only if there are more letters after this group
			if i != len(letters)-1 {
				result += " "
			}
			count = 0
		}
	}

	// Step 3: End with newline
	result += "\n"
	return result
}

