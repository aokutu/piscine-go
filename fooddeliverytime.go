package piscine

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

    orderItems := strings.Fields(order) // assuming items separated by space
    totalTime := 0

    for _, item := range orderItems {
        found := false
        for _, menuItem := range menu {
            if item == menuItem.Name {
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

