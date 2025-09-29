package piscine

type NodeL struct {
	Data interface{}
	Next *NodeL
}

type List struct {
	Head *NodeL
	Tail *NodeL
}

func ListPushFront(l *List, data interface{}) {
	newNode := &NodeL{Data: data}

	if l.Head == nil {
		// List is empty: new node becomes head AND tail
		l.Head = newNode
		l.Tail = newNode
	} else {
		// Insert new node before current head
		newNode.Next = l.Head
		l.Head = newNode
	}
}
