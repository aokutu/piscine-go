package piscine

func ReverseMenuIndex(menu []string) []string {
	newmenu := make([]string, len(menu))
	for i := len(menu) - 1; i >= 0; i-- {
		newmenu[len(menu)-1-i] = menu[i]
	}
	return newmenu
}
