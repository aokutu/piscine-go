package piscine

func LoafOfBread(str string) string {
	onlyLetters := ""

	// Step 1: Build a string with letters only
	for i := 0; i < len(str); i++ {
		ch := str[i]
		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') {
			onlyLetters += string(ch)
		}
	}

	result := ""
	for i := 0; i+5 <= len(onlyLetters); i += 5 {
		// Append the 5-letter group
		result += onlyLetters[i : i+5]

		// Add space if there's another full group after this
		if i+5 < len(onlyLetters) {
			result += " "
		}
	}

	// Always end with newline
	result += "\n"
	return result
}
