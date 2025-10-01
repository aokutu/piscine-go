package piscine

func BTreeApplyInorder(root *TreeNode, f func(...interface{}) (int, error)) {
	if root == nil {
		return
	}
	// Traverse left subtree
	BTreeApplyInorder(root.Left, f)
	// Apply function f to current node's Data
	f(root.Data)
	// Traverse right subtree
	BTreeApplyInorder(root.Right, f)
}
