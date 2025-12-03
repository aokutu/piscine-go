package piscine

func Compact(ptr *[]string) int {

	b := *ptr
	cleanb := []string{}

	for _, ch := range b {
		if ch != "" {
			cleanb = append(cleanb, ch)
		}
	}

	*ptr = cleanb

	return len(cleanb)
}
