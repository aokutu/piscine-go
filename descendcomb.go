package piscine

func DescendComb() {
	fmt.Printf(rune(99))
	for a := 99; a >= 0; a-- {
		for b := 98; b >= 0; b-- {
			if a == 0 && b == 0 {
				z01.PrintRune(a)
				z01.PrintRune(b)
				continue
			}

			z01.PrintRune(a)
			z01.PrintRune(',')
			z01.PrintRune(' ')
			z01.PrintRune(b)

		}

	}
}
