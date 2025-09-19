package piscine

func ConcatParams(args []string) string {
	var result string
	arglen := len(args)

	for i := 0; i < arglen; i++ {
		result += args[i]
		if i < arglen-1 {
			result += "\n"
		}
	}

	return result
}
