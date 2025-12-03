package piscine

import (
	"strings"
)

type MenuItem struct {
	Name string
	Time int
}

func FoodDeliveryTime(order string) int {
	menu := []MenuItem{
		{"burger", 15},
		{"chips", 10},
		{"nuggets", 12},
	}

	// Return 404 if the input has leading or trailing spaces
	if len(order) == 0 || order[0] == ' ' || order[len(order)-1] == ' ' {
		return 404
	}

	orderItems := strings.Split(order, " ")
	totalTime := 0

	for _, item := range orderItems {
		found := false
		for _, menuItem := range menu {
			if strings.EqualFold(item, menuItem.Name) {
				totalTime += menuItem.Time
				found = true
				break
			}
		}
		if !found {
			return 404
		}
	}
	return totalTime
}
