package piscine

type TreeNode struct {
	Data  string
	Left  *TreeNode
	Right *TreeNode
}

func findMin(node *TreeNode) *TreeNode {
	current := node
	for current.Left != nil {
		current = current.Left
	}
	return current
}

func BTreeDeleteNode(root, node *TreeNode) *TreeNode {
	if root == nil || node == nil {
		return root
	}
	if node.Data < root.Data {
		root.Left = BTreeDeleteNode(root.Left, node)
	} else if node.Data > root.Data {
		root.Right = BTreeDeleteNode(root.Right, node)
	} else {
		if root.Left == nil {
			return root.Right
		} else if root.Right == nil {
			return root.Left
		} else {
			successor := findMin(root.Right)
			root.Data = successor.Data
			root.Right = BTreeDeleteNode(root.Right, successor)
		}
	}
	return root
}
