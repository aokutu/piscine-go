package piscine

func SplitWhiteSpaces(s string) []string {
	var output []string
	start := 0

	for a := 0; a < len(s); a++ {
		if s[a] == ' ' || s[a] == '\n' || s[a] == '\t' {
			if start < a { 
				output = append(output, s[start:a])
			}
			start = a + 1
		}
	}

	if start < len(s) { 
		output = append(output, s[start:])
	}

	return output
}
