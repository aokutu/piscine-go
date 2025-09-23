// piscine/map.go
package piscine

func Map(f func(int) bool, a []int) []bool {

	for _, v := range a {
		f(v)
	}

}
