package piscine

func LoafOfBread(str string) string {
	// Step 1: Filter letters only
	letters := ""
	for i := 0; i < len(str); i++ {
		if (str[i] >= 'a' && str[i] <= 'z') || (str[i] >= 'A' && str[i] <= 'Z') {
			letters += string(str[i])
		}
	}

	// Step 2: Add 5-letter groups only
	result := ""
	for i := 0; i+5 <= len(letters); i += 5 {
		result += letters[i : i+5]
		if i+5 < len(letters) {
			result += " "
		}
	}

	result += "\n"
	return result
}
