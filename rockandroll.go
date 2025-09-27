package piscine

func RockAndRoll(n int) string {
	results := ""
	if n%2 == 0 {
		results = "rock\n"
	}
	if n%3 == 0 {
		results = "roll\n"
	}

	if n%3 == 0 && n%2 == 0 {
		results = "rock and roll\n"
	}

	if n < 0 {
		results = "error: number is negative\n"
	}
	if results == "" {
		results = "error: non divisible\n"
	}

	return results
}
