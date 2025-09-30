package piscine

/*
	type NodeL struct {
		Data interface{}
		Next *NodeL
	}///

type List struct {
	Head *NodeL
	Tail *NodeL
}
 */
func ListPushBack(l *List, data interface{}) {
	newNode := &NodeL{Data: data}

	if l.Head == nil {
		// List is empty, so new node becomes head AND tail
		l.Head = newNode
		l.Tail = newNode
	} else {
		// List is not empty — add to the end
		l.Tail.Next = newNode
		l.Tail = newNode
	}
}
