package main
 import "fmt"
func main() {

DescendComb()	
}

func DescendComb() {

	for a:=99; a >=0 ;a-- {
			for b:=98; b >=0 ;b-- {
				if a == 0 && b == 0 {
					fmt.Print(a," ",b)
					continue
				}
				fmt.Print(a," ",b, ", ")
		
	}
		
	}
}
