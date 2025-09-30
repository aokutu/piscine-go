package piscine

func ListRemoveIf(l *List, data_ref interface{}) {
	// Remove matching nodes at the head
	for l.Head != nil && l.Head.Data == data_ref {
		l.Head = l.Head.Next
	}

	// Handle empty list after head removals
	if l.Head == nil {
		l.Tail = nil
		return
	}

	// Remove matching nodes in the rest of the list
	prev := l.Head
	curr := l.Head.Next

	for curr != nil {
		if curr.Data == data_ref {
			prev.Next = curr.Next
			if curr == l.Tail {
				l.Tail = prev
			}
		} else {
			prev = curr
		}
		curr = curr.Next
	}
}
