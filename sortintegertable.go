package piscine

func SortIntegerTable(table []int) []int {

	for a := 0; a <= len(table)-1; a++ {
		for b := 0; b < len(table)-1-a; b++ {
			if table[b] > table[b+1] {
				table[b], table[b+1] = table[b+1], table[b]
			}

		}
	}
	return table
}
