package piscine

func SplitWhiteSpaces(s string) []string {
	var output []string
	start := 0

	for a := 0; a < len(s); a++ {
		if s[a] == ' ' || s[a] == '\n' || s[a] == '\t' {
			if start < a { // <-- prevents empty strings
				output = append(output, s[start:a])
			}
			start = a + 1
		}
	}

	if start < len(s) { // avoid final empty token
		output = append(output, s[start:])
	}

	return output
}
