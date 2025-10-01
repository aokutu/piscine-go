package piscine

func BTreeApplyByLevel(root *TreeNode, f func(...interface{}) (int, error)) {
	if root == nil {
		return
	}

	queue := []*TreeNode{root}

	for len(queue) > 0 {
		// Dequeue the first node
		current := queue[0]
		queue = queue[1:]

		// Apply function f
		f(current.Data)

		// Enqueue left child if exists
		if current.Left != nil {
			queue = append(queue, current.Left)
		}

		// Enqueue right child if exists
		if current.Right != nil {
			queue = append(queue, current.Right)
		}
	}
}
