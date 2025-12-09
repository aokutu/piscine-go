package piscine

func LoafOfBread(str string) string {
    newstring := ""
    for _, ch := range str {
        if ch != ' ' {
            newstring = newstring + string(ch)
        }
    }
    if len(newstring) < 5 {
        return "Invalid Output\n"
    }

    newstring2 := ""
    count := 0
    for a := 0; a < len(newstring); a++ {
        if (a+1)%6 != 0 {
            newstring2 = newstring2 + string(newstring[a])
            count++
        }

        if count == 5 && a != len(newstring)-1 { // Only add space if not at end
            newstring2 = newstring2 + " "
            count = 0
        }
    }

    newstring2 = newstring2 + "\n"
    return newstring2
}
