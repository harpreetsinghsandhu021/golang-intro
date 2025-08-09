package algorithmns

import "math"

// Merge BSTs to Create Single BST

// ## Problem Understanding
// We're given a list of binary search trees (BSTs), and we need to merge them into a single valid BST if possible. For the merge to be valid:
// 1. Each BST has a unique root value.
// 2. Each tree can be connected to another tree by identifying a leaf node with the same value as another tree's root.
// 3. The final tree must be a valid BST.
//
// ## Solution Approach:
// 1. Identify all possible connections (root values that match leaf values)
// 2. Find the final root (the root that cannot be a leaf in any other tree)
// 3. Build the merged tree by connecting trees
// 4. Validate if the merged tree is a valid BST

func canMerge(trees []*Node) *Node {
	// Map to store each root value to its corresponding tree for quick lookups
	rootMap := make(map[int]*Node)

	// Map to count occurences of each value in all trees
	// - If a value appears once, it's either a root that won't be connected
	// to another tree or a leaf that won't have another tree connected to it
	// If a value appears twice, it's likely a root of one tree and leaf of another
	valueCount := make(map[int]int)

	// Populate our maps
	for _, tree := range trees {
		// Map each tree's root value to its
		rootMap[tree.Value] = tree

		// Count the root value
		valueCount[tree.Value]++

		// Count leaf values
		if tree.Left != nil {
			valueCount[tree.Left.Value]++
		}
		if tree.Right != nil {
			valueCount[tree.Right.Value]++
		}
	}

	// Find the root of the final merged tree
	// We look for a tree whose root value appears exactly once in valueCount
	var finalRoot *Node
	for _, tree := range trees {
		if valueCount[tree.Value] == 1 {
			finalRoot = tree
			break
		}
	}

	// If not final root is found, merging is impossible,
	// This happens when every value appears at least twice,
	// meaning every tree would need to be connected to some other tree
	if finalRoot == nil {
		return nil
	}

	// Track which trees we've already used in our merging process
	// This helps ensure each tree is used exactly once
	used := make(map[int]bool)
	used[finalRoot.Value] = true // Mark final root as used

	// Track all leaf values to ensure each leaf value is unique
	// in the final BST. This is important because duplicate values in a
	// BST violate its property
	leafValues := make(map[int]bool)

	// Try to merge all trees while validating BST property
	// We pass min and max values to ensure the tree remains a valid BST after merging
	if !mergeBSTs(finalRoot, rootMap, used, leafValues, math.MinInt32, math.MaxInt32) {
		return nil // Merging failed
	}

	// Check if we've used all trees - if not, some trees could'nt be merged
	if len(used) != len(trees) {
		return nil
	}

	return finalRoot
}

// Helper function that recursively merges trees and validates BST properties
func mergeBSTs(
	root *Node,
	rootMap map[int]*Node,
	used map[int]bool,
	leafValues map[int]bool,
	min, max int) bool {
	if root == nil {
		return true
	}

	if root.Value <= min || root.Value >= max {
		return false
	}

	// If this is a leaf node that matches a tree root, we can merge
	if root.Left == nil && root.Right == nil {
		if tree, exists := rootMap[root.Value]; exists && !used[root.Value] {

			// We found a tree whose root matches this leaf value
			used[root.Value] = true // Mark the tree as used

			// Merge by connecting the tree's children to this leaf node
			root.Left = tree.Left
			root.Right = tree.Right
		}
	}

	// If this is a leaf node (after potential merging),
	// Check for uniqueness
	if root.Left == nil && root.Right == nil {
		if leafValues[root.Value] {
			return false // We found a duplicate leaf value, which Violates
		}
		leafValues[root.Value] = true // Mark this leaf value as seen
	}

	// Recursively merge and validate left subtree
	// For left child, the maximum allowed value is the current node's value
	if !mergeBSTs(root.Left, rootMap, used, leafValues, min, root.Value) {
		return false
	}

	// Recursively merge and validate Right subtree
	// For Right child, the minimum allowed value is the current node's value
	if !mergeBSTs(root.Right, rootMap, used, leafValues, root.Value, max) {
		return false
	}

	return true
}
