package algorithmns

import "fmt"

type Node struct {
	Value       int
	Left, Right *Node
	Height      int
}

type AVLTree struct {
	Root *Node
}

func NewAVLTree() *AVLTree {
	return &AVLTree{}
}

// Returns the height of a node
func height(n *Node) int {
	if n == nil {
		return -1
	}

	return n.Height
}

// Calculates the balance factor of a node,
// which is the differnce b/w the height of the left subtree
// and the height of the right subtree.
// A balance factor of:
// 0 means the node is balanced
// >1 means the node is left-heavy(left subtree is taller)
// <1 means the node is right-heavy(right subtree is taller)
func balanceFactor(n *Node) int {
	if n == nil {
		return 0
	}

	return height(n.Left) - height(n.Right)
}

// Recalculates and updates the height of a node based on the heights
// of its children.
// The height of a node is 1 + the maximum height of its children.
func updateHeight(n *Node) {
	if n == nil {
		return
	}

	leftHeight := height(n.Left)
	rightHeight := height(n.Right)

	if leftHeight > rightHeight {
		n.Height = leftHeight + 1
	} else {
		n.Height = rightHeight + 1
	}
}

// Performs a right rotation around the given node.
// This is used to balance a left-heavy structure
// Before rotation:
//
//	    y
//	   / \
//	  x   T3
//	 / \
//	T1  T2
//
// After rotation:
//
//	  x
//	 / \
//	T1  y
//	   / \
//	  T2  T3
func rotateRight(y *Node) *Node {
	x := y.Left
	T2 := x.Right

	// Rotation
	x.Right = y
	y.Left = T2

	// Update heights
	updateHeight(y)
	updateHeight(x)

	return x
}

// rotateLeft performs a left rotation around the given node.
// This is used to balance a right-heavy subtree.
//
// Before rotation:
//
//	  x
//	 / \
//	T1  y
//	   / \
//	  T2  T3
//
// After rotation:
//
//	    y
//	   / \
//	  x   T3
//	 / \
//	T1  T2
func rotateLeft(x *Node) *Node {
	y := x.Right
	T2 := y.Left

	// Rotation
	y.Left = x
	x.Left = T2

	// Update heights
	updateHeight(x)
	updateHeight(y)

	return y
}

// Ensures that a node maintains the AVL balance property.
// If the node has a balance factor outside the range [-1, 1]
// rotations are performed to rebalance the subtree.
// There are four cases to handle:
// 1. Left-Left case   (balance factor > 1, left child balance factor >= 0)
// 2. Left-Right case  (balance factor > 1, left child balance factor < 0)
// 3. Right-Right case (balance factor < -1, right child blance factor <= 0)
// 4. Right-Left case  (balance factor < -1, right child balance factor > 0)
func balance(n *Node) *Node {
	if n == nil {
		return nil
	}

	updateHeight(n)
	bf := balanceFactor(n)

	// Left heavy
	if bf > 1 {
		// Left-Right case
		if balanceFactor(n.Left) < 0 {
			n.Left = rotateLeft(n.Left)
		}

		// Left-Left case
		return rotateRight(n)
	}

	// Right heavy
	if bf < -1 {
		// Right-Left case
		if balanceFactor(n.Right) > 0 {
			n.Right = rotateRight(n.Right)
		}

		// Right-Right case
		return rotateLeft(n)
	}

	return n
}

// Adds a new value to the tree while maintaning the AVL balance property.
// If the value already exists in the tree, it does nothing.
func (t *AVLTree) Insert(value int) {
	t.Root = insert(t.Root, value)
}

// Helper function to recursively insert and balance the tree
// It returns the new root of thesubtree after insertion and balancing
func insert(node *Node, value int) *Node {
	if node == nil {
		return &Node{Value: value, Height: 0}
	}

	if value < node.Value {
		node.Left = insert(node.Left, value)
	} else if value > node.Value {
		node.Right = insert(node.Right, value)
	} else {
		return node
	}

	return balance(node)
}

// Checks if a value exists in the tree.
func (t *AVLTree) Search(value int) bool {
	return search(t.Root, value)
}

// Helper function to recursively search for a value in the tree.
func search(node *Node, value int) bool {
	if node == nil {
		return false
	}

	if value == node.Value {
		return true
	}

	if value < node.Value {
		return search(node.Left, value)
	}

	return search(node.Right, value)
}

// Finds the node with the minimum value in a subtree
// In a BST, this is the leftmost node
func findMin(node *Node) *Node {
	current := node
	for current != nil && current.Left != nil {
		current = current.Left
	}

	return current
}

func (t *AVLTree) Delete(value int) {
	t.Root = deleteNode(t.Root, value)
}

func deleteNode(node *Node, value int) *Node {
	if node == nil {
		return nil
	}

	if value < node.Value {
		node.Left = deleteNode(node.Left, value)
	} else if value > node.Value {
		node.Right = deleteNode(node.Right, value)
	} else {
		// Node with the value to be deleted found

		// CASE 1: Leaf node or node with only one child
		if node.Left == nil {
			return node.Right
		} else if node.Right == nil {
			return node.Left
		}

		// CASE 2: Node with two children
		// Get the inorder successor (smallest in the right subtree)
		successor := findMin(node.Right)
		node.Value = successor.Value

		// Delete the inorder successor
		node.Right = deleteNode(node.Right, successor.Value)
	}

	return balance(node)
}

func PrintAVLTree(node *Node, level int) {
	if node == nil {
		return
	}

	indent := ""
	for i := 0; i < level; i++ {
		indent += "  "
	}

	fmt.Printf("%s%d (h=%d, bf=%d)", indent, node.Value, node.Height, balanceFactor(node))
	PrintAVLTree(node.Left, level+1)
	PrintAVLTree(node.Right, level+1)
}
