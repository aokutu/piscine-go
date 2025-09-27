package piscine

func FoodDeliveryTime(order string) int {
	var output int
	if order == "burger" {
		output += 15
	}

	if order == "chips" {
		output += 10
	}

	if order == "nuggets" {
		output += 12
	} else {
		return 404
	}
	return output
}
