package algorithmns

import (
	"strconv"
	"strings"
)

// Represents a node in a binary tree.
// It contains the item value and pointers to parent, left child and right child nodes.
type Tree struct {
	Item   int
	Parent *Tree
	Left   *Tree
	Right  *Tree
}

func NewTree(item int) *Tree {
	return &Tree{
		Item: item,
	}
}

// Searching in a tree
// Start at the root, unless it contains the query key x, proceed
// either left or right depending upon whether x occurs before or after the root key
// This algo runs in O(h) time, where h is the height of the tree
func SearchTree(tree *Tree, x int) *Tree {
	if tree == nil {
		return nil
	}

	if tree.Item == x {
		return tree
	}

	if x < tree.Item {
		return SearchTree(tree.Left, x)
	} else {
		return SearchTree(tree.Right, x)
	}
}

// Finding Minimum and Maximum elements in a tree
// The smallest key must reside in the left subtree of the root, since
// all keys in the left subtree have value less than of the root.
// The minimum element must be the leftmost descendant of the root.
func (tree *Tree) FindMinimum() *Tree {
	if tree == nil {
		return nil
	}

	min := tree
	for min.Left != nil {
		min = min.Left
	}

	return min
}

// Traversal in a tree
func (tree *Tree) TraverseTree() []int {
	var result []int
	inOrderTraversal(tree, result)
	return result
}

func inOrderTraversal(tree *Tree, result []int) {
	if tree != nil {
		inOrderTraversal(tree.Left, result)
		result = append(result, tree.Item)
		inOrderTraversal(tree.Right, result)
	}
}

// Insertion in a tree
func (tree *Tree) Insert(x int) *Tree {
	if tree == nil {
		return &Tree{
			Item: x,
		}
	}

	if x < tree.Item {
		if tree.Left == nil {
			tree.Left = &Tree{
				Item:   x,
				Parent: tree,
			}
		} else {
			tree.Left.Insert(x)
		}
	} else {
		if tree.Right == nil {
			tree.Right = &Tree{
				Item:   x,
				Parent: tree,
			}
		} else {
			tree.Right.Insert(x)
		}
	}

	return tree
}

func (tree *Tree) Visualize() string {
	if tree == nil {
		return "Empty tree"
	}

	// Get the lines for this tree
	lines := getTreeLines(tree)

	// Join all lines with newlines
	return strings.Join(lines, "\n")
}

// getTreeLines returns the lines needed to print a subtree rooted at 'node'
func getTreeLines(node *Tree) []string {
	if node == nil {
		return []string{}
	}

	// Convert node value to string
	nodeStr := strconv.Itoa(node.Item)

	// Case 1: No children
	if node.Left == nil && node.Right == nil {
		return []string{nodeStr}
	}

	// Case 2: Get lines for left and right subtrees
	leftLines := getTreeLines(node.Left)
	rightLines := getTreeLines(node.Right)

	// Calculate space padding
	leftWidth := 0
	if len(leftLines) > 0 {
		for _, line := range leftLines {
			if len(line) > leftWidth {
				leftWidth = len(line)
			}
		}
	}

	firstLine := strings.Repeat(" ", leftWidth) + nodeStr
	secondLine := strings.Repeat(" ", leftWidth) + "/"

	if node.Right != nil {
		secondLine += "\\"
	}

	// Combine results
	result := []string{firstLine, secondLine}

	// Adjust left and right lines to fit side by side
	maxLines := max(len(leftLines), len(rightLines))
	for i := 0; i < maxLines; i++ {
		leftLine := ""
		if i < len(leftLines) {
			leftLine = leftLines[i]
		}

		rightLine := ""
		if i < len(rightLines) {
			rightLine = rightLines[i]
		}

		// Pad left line to separate from right
		paddedLeftLine := leftLine + strings.Repeat(" ", leftWidth-len(leftLine))

		result = append(result, paddedLeftLine+" "+rightLine)
	}

	return result
}

// max returns the maximum of two integers
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
