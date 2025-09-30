package piscine

type NodeL struct {
	Data interface{}
	Next *NodeL
}

type List struct {
	Head *NodeL
	Tail *NodeL
}

// ListPushFront inserts a new element at the beginning of the list
func ListPushFront(l *List, data interface{}) {
	newNode := &NodeL{Data: data, Next: l.Head}
	l.Head = newNode

	if l.Tail == nil {
		// If the list was empty, both head and tail should point to the new node
		l.Tail = newNode
	}
}
	