package algorithmns

// Merges two binary trees into a new tree
// The value of each node in the merged tree is the sum of the
// corresponding nodes in the two input trees.
// If a node exists in only tree, that node's value is used in the merged tree
func MergeTrees(tree1 *Tree, tree2 *Tree) *Tree {
	// If one of the trees is nil, return the other tree
	if tree1 == nil {
		return cloneTree(tree2)
	}

	if tree2 == nil {
		return cloneTree(tree1)
	}

	// Create a new node with the sum of the values
	mergedTree := &Tree{
		Item: tree1.Item + tree2.Item,
	}

	// Recursively merge the left subtrees
	mergedTree.Left = MergeTrees(tree1.Left, tree2.Left)
	if mergedTree.Left != nil {
		mergedTree.Left.Parent = mergedTree
	}

	// Recursively merge the right subtrees
	mergedTree.Right = MergeTrees(tree1.Right, tree2.Right)
	if mergedTree.Right != nil {
		mergedTree.Right.Parent = mergedTree.Right
	}

	return mergedTree
}

func cloneTree(tree *Tree) *Tree {
	if tree == nil {
		return nil
	}

	cloned := &Tree{
		Item: tree.Item,
	}

	cloned.Left = cloneTree(tree.Left)
	if cloned.Left != nil {
		cloned.Left.Parent = cloned.Left
	}

	cloned.Right = cloneTree(tree.Right)
	if cloned.Right != nil {
		cloned.Right.Parent = cloned.Right
	}

	return cloned
}
