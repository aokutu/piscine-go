package piscine

func ConcatParams(args []string) string {
	var newstring string
	for a := 0; a <= len(args)-1; a++ {
		newstring = newstring + args[a] + "\n"
	}
	return newstring
}
