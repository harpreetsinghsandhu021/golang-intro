package algorithmns

import (
	"fmt"
	"math"
)

// ## Bin-Packing Problem and Best-Fit Heuristic
// Problem statement:
// - You have n metal objects with weights bw 0 and 1 kg.
// - You need to pack these objects into bins, where each bin can hold a maximum
// of 1 kg.
// - The goal is to minimize the number of bins

// ## Best-Fit Heuristic
// The best fit heuristic is a specific strategy for solving this problem:
// For each object:
// - Find the partially filled bin that would have the smallest remaning space after placing this object
// - If the object fits in this bin, place it there
// - If no bin can accomodate the object, create a new bin

// ## Approach using a BST
// We'll use a self-balancing BST to store bins sorted by their remaninig capacity.
// Each node in the tree will represent a bin with its remaning capacity
// For each object weight, we'll search the tree for the bin with the smallest remaining
// capacity that can still accomodate the object.

type Bin struct {
	id       int
	capacity float64
}

// Implements the best-fit heuristic for bin packing
// Returns the number of bins needed
func BestFitBinPacking(weights []float64) int {
	if len(weights) == 0 {
		return 0
	}

	// We'll be using AVL trees to maintain remaning spaces in bins
	// The tree will store will remaining space as rs * 10000 as integer to avoid
	// floating point issues.
	// Moreover, It will help us to mantain the time complexity of O(nlogn), n being the number of objects
	// whose weights we are given.
	tree := NewAVLTree()

	// Map to track bins by their remaining space values
	// Multiple bins can have the same remaining space
	binMap := make(map[int][]*Bin)

	// Count of bins used
	binCount := 0

	for _, weight := range weights {
		if weight > 1.0 {
			// Skip objects that won't fit in any bin
			continue
		}

		fmt.Println(weight)
		bestBinSpace := findBestBin(tree, int(math.Ceil(weight*10000)))

		if bestBinSpace == -1 {
			// No bin can accomodate this object, create new bin
			binCount++
			bin := &Bin{
				id:       binCount - 1,
				capacity: 1.0 - weight,
			}

			// Insert the new bin's remaning space into the tree
			tree.Insert(int(bin.capacity * 10000))

			// Add to the map
			binMap[int(bin.capacity*10000)] = append(binMap[int(bin.capacity*10000)], bin)
		} else {
			// Found a bin that can accomodate this object
			remainingSpaceKey := bestBinSpace

			// Get one bin with this remaining space
			bins := binMap[remainingSpaceKey]
			bin := bins[len(bins)-1]

			// Remove this bin from the map and tree
			binMap[remainingSpaceKey] = bins[:len(bins)-1]

			if len(binMap[remainingSpaceKey]) == 0 {
				delete(binMap, remainingSpaceKey)
				tree.Delete(remainingSpaceKey)
			}

			// Update the bin's remaining space
			bin.capacity = bin.capacity - weight

			// Add the bin back with its new remaining space
			if int(bin.capacity*10000) > 0 {
				tree.Insert(int(bin.capacity * 10000))
				binMap[int(bin.capacity*10000)] = append(binMap[int(bin.capacity*10000)], bin)
			}

		}
	}

	return binCount
}

// Finds the bin with smallest remaining space that can fit an object.
// It returns the remaining space value of the bin, or -1 if no bin can fit the object.
func findBestBin(tree *AVLTree, requiredSpace int) int {
	if tree.Root == nil {
		return -1
	}

	current := tree.Root
	bestSoFar := -1

	for current != nil {
		if current.Value >= requiredSpace {
			fmt.Println("here", current.Value, requiredSpace)
			// This bin can fit the object
			bestSoFar = current.Value

			// Try to find a better fit in the left subtree
			current = current.Left
		} else {
			fmt.Println("in right tree")
			// This bin can't fit the object, try the right subtree
			current = current.Right
		}
	}

	return bestSoFar
}
