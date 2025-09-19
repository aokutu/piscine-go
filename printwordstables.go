package piscine

func PrintWordsTables(a []string) {

	for _, word := range a {

		for _, letter := range word {
			z01.PrintRune(letter)
		}
		z01.PrintRune('\n')
	}

}

