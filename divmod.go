package piscine

func DivMod(a int, b int, div *int, mod *int) {
	div = new(int)
	mod = new(int)
	*div = a / b
	*mod = a % b
}
