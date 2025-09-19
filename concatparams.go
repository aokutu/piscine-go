package piscine

func ConcatParams(args []string) string {
	var newstring string
	arglen := len(args)
	if arglen >= 2 {
		for a := 0; a <= len(args)-2; a++ {
			newstring = newstring + args[a] + "\n"
		}

		newstring = newstring + args[len(args)-1] + "\n"
	}

	if arglen == 1 {
		newstring = newstring + args[len(args)-1] + "\n"
	}
	if arglen < 1 {
		newstring = newstring + "\n"
	}

	return newstring
}
