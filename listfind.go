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
