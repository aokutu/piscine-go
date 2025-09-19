package piscine

func SplitWhiteSpaces(s string) []string {
	var output []string
	var start int
	var end int
	for a := 0; a <= len(s)-1; a++ {

		if s[a] == ' ' || s[a] == '\n' || s[a] == '\t' {
			end = a
			output = append(output, string(s[start:end]))
			start = end + 1
		}

	}

	output = append(output, string(s[start:]))

	return output
}
