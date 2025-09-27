package piscine

func LoafOfBread(str string) string {
	// Step 1: Extract letters only
	letters := ""
	for i := 0; i < len(str); i++ {
		if (str[i] >= 'a' && str[i] <= 'z') || (str[i] >= 'A' && str[i] <= 'Z') {
			letters += string(str[i])
		}
	}

	// Step 2: Group letters in groups of 5, include last incomplete group
	result := ""
	for i := 0; i < len(letters); i += 5 {
		end := i + 5
		if end > len(letters) {
			end = len(letters)
		}
		result += letters[i:end]
		if end < len(letters) {
			result += " "
		}
	}

	// Step 3: Add newline
	result += "\n"
	return result
}
