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

	// Split by spaces without trimming automatically
	orderItems := strings.Split(order, " ")
	totalTime := 0

	for _, item := range orderItems {
		item = strings.TrimSpace(item) // remove any extra spaces around each item
		if item == "" {
			continue // skip empty parts
		}

		found := false
		for _, menuItem := range menu {
			if strings.EqualFold(item, menuItem.Name) {
				totalTime += menuItem.Time
				found = true
				break
			}
		}
		if !found {
			return 404 // unknown item
		}
	}
	return totalTime
}
