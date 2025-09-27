// You can edit this code!
// Click here and start typing.
package piscine

func LoafOfBread(str string) string {
    newstring := ""
    count := 0  // count letters added
    for a := 0; a < len(str); a++ {
        if (str[a] >= 'a' && str[a] <= 'z') || (str[a] >= 'A' && str[a] <= 'Z') {
            newstring += string(str[a])
            count++
            if count%6 == 0 {
                newstring += " "
            }
        }
    }
    newstring += "\n"
    return newstring
}

