package piscine

func PointOne(n *int) {
	b := 1
	n = &b
	fmt.Print(*n)
}
