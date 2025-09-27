package piscine

func LoafOfBread(str string) string {
	result := ""
	letterCount := 0

	for i := 0; i < len(str); i++ {
		ch := str[i]

		if (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') {
			result += string(ch)
			letterCount++

			if letterCount%5 == 0 {
				result += " "
			}
		}
	}

	if len(result) > 0 && result[len(result)-1] == ' ' {
		// optional: remove trailing space
		result = result[:len(result)-1]
	}

	result += "\n"
	return result
}
