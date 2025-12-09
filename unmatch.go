package piscine

func Unmatch(a []int) int {
    check := make(map[int]int)
    for _, nbr := range a {
        check[nbr]++
    }
    for nbr, count := range check {
        if count%2 != 0 {
            return nbr
        }
    }
    return -1 // if none found
}
