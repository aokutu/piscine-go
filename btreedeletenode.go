package piscine

func BTreeDeleteNode(root, node *TreeNode) *TreeNode {
	if root == nil {
		return nil
	}
	if node.Data < root.Data {
		root.Left = BTreeDeleteNode(root.Left, node)
	} else if node.Data > root.Data {
		root.Right = BTreeDeleteNode(root.Right, node)
	} else {
		if root.Left == nil {
			return root.Right
		}
		if root.Right == nil {
			return root.Left
		}
		tmp := root.Right
		for tmp.Left != nil {
			tmp = tmp.Left
		}
		root.Data = tmp.Data
		root.Right = BTreeDeleteNode(root.Right, tmp)
	}
	return root
}
