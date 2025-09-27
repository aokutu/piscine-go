package piscine

func LoafOfBread(str string) string {
    newstring := ""
    count := 0 // count letters added (ignoring spaces)
    for a := 0; a < len(str); a++ {
        if str[a] == ' ' {
            newstring += " "
        } else if (str[a] >= 'a' && str[a] <= 'z') || (str[a] >= 'A' && str[a] <= 'Z') {
            newstring += string(str[a])
            count++
            if count%5 == 0 {
                newstring += " "
            }
        }
    }
    newstring += "\n"
    return newstring
}

