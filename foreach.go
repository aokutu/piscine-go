// piscine/foreach.go
package piscine

func main() {}

func ForEach(f func(int), a []int) {
	for _, v := range a {
		f(v)
	}
}

