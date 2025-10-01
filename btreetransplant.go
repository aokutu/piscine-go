package piscine

func BTreeTransplant(root, node, rplc *TreeNode) *TreeNode {
	if node == nil {
		return root
	}

	if node.Parent == nil {
		// node is root
		if rplc != nil {
			rplc.Parent = nil
		}
		return rplc
	}

	// Update parent's child pointer
	if node == node.Parent.Left {
		node.Parent.Left = rplc
	} else {
		node.Parent.Right = rplc
	}

	// Update rplc's parent pointer
	if rplc != nil {
		rplc.Parent = node.Parent
	}

	return root
}
