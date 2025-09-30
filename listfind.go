package piscine

func ListFind(l *List, ref interface{}) *interface{} {
	current := l.Head
	for current != nil {
		if CompStr(current.Data, ref) {
			return &current.Data
		}
		current = current.Next
	}
	return nil
}

func CompStr(a, b interface{}) bool {
	switch va := a.(type) {
	case string:
		vb, ok := b.(string)
		return ok && va == vb
	case int:
		vb, ok := b.(int)
		return ok && va == vb
	// add other type comparisons as needed
	default:
		return false
	}
}
