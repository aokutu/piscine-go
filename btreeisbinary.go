package piscine

func BTreeIsBinary(root *TreeNode) bool {
	return isBSTHelper(root, "", "", false, false)
}

func isBSTHelper(node *TreeNode, min string, max string, hasMin bool, hasMax bool) bool {
	if node == nil {
		return true
	}

	data := node.Data

	// Check min boundary
	if hasMin && data <= min {
		return false
	}

	// Check max boundary
	if hasMax && data >= max {
		return false
	}

	// Left subtree: max boundary is current node's data
	if !isBSTHelper(node.Left, min, data, hasMin, true) {
		return false
	}

	// Right subtree: min boundary is current node's data
	if !isBSTHelper(node.Right, data, max, true, hasMax) {
		return false
	}

	return true
}
