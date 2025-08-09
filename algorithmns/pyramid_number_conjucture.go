package algorithmns

import (
	"fmt"
	"sort"
)

// A pyrimidal number is a number that reprsents the count of items arranged in a pyramid-shaped stack.
// The pyrimidal number conjecture states that every positive integer can be reprsented by the sum of
// at most five such pyramidal numbers.
// In mathematical terms:
// - For any positive integer n, there exist square pyramidal numbers p1, p2, p3, p4, and p5 such that
// n  = p1 + p2 + p3 + p4 + p5
// Square Pyramidal numbers are given by the formula:
// P(m) = m(m+1)(2m+1)/6
// These numbers count speheres arranged in a pyramid with a square base, where each layers is a perfect
// square. The sequence begins:
// 1, 5, 14, 30, 55, 91, 140, 204, 285 ...

// Calculates the mth square pyramidal number using the formula m(m+1)(2m+1)/6
// For e.g: SquarePyramidal(3) = 3(3+1)(2*3+1)/6 = 3*4*7/6 = 14
// For e.g: SquarePyramidal(3) = 2(2+1)(2*2+1)/6 = 2*3*5/6 = 5
func SquarePyramidal(m int) int {
	return (m * (m + 1) * (2*m + 1)) / 6
}

// Creates a slice containing all pyramidal numbers up to a given maximum
// This function builds our base set of numbers that we'll use in our representations
func GeneratePyramidalNumbers(max int) []int {
	var pyrimidalNumbers []int
	m := 1

	for {
		// Calculate the next pyramidal number
		pyr := SquarePyramidal(m)

		// Stop once we exceed our maximum
		if pyr > max {
			break
		}

		// Add this pyramidal number to our collection
		pyrimidalNumbers = append(pyrimidalNumbers, pyr)
		m++
	}

	return pyrimidalNumbers
}

// Represents a sum of two pyramidal numbers
// This helps us reconstruct the actual numbers used in the representation
type Pair struct {
	sum int // the actual sum value
	// indexes in the pyramidal numbers array that form this sum
	idx1 int
	idx2 int
}

// Determines if a number can be represented as the sum of at most maxPyramids pyramidal numbers
// Returns both a boolean result and the actual representation if one exists
func IsRepresentable(n int, maxPyramids int, pyrNumbers []int) (bool, []int) {
	// STEP 1: Handle edge cases
	// If we're not allowed to use any pyramidal numbers, no reprsentation exists
	if maxPyramids <= 0 {
		return false, nil
	}

	// STEP 2: Check if n is a single pyramidal number
	// We just need to find n in our list
	for _, pyr := range pyrNumbers {
		if pyr == n {
			return true, []int{pyr}
		}

		// We can stop early if we've passed n since the list is sorted
		if pyr > n {
			break
		}
	}

	// If we can only use one number and did'nt find a representation, return false
	if maxPyramids == 1 {
		return false, nil
	}

	// STEP 3: Build the two-table - all possible sum of two pyramidal numbers
	twoTable := make([]Pair, 0)

	for i := 0; i < len(pyrNumbers); i++ {
		for j := i; j < len(pyrNumbers); j++ { // Start at i to avoid duplicates like (a+b) and (b+a)
			sum := pyrNumbers[i] + pyrNumbers[j]

			// Only exceed sums that don't exceed the target
			if sum <= n {
				twoTable = append(twoTable, Pair{sum, i, j})
			}
		}
	}

	// STEP 4: Sort the two-table to enable binary search
	// This is crucial for O(log n) lookup time
	sort.Slice(twoTable, func(i, j int) bool {
		return twoTable[i].sum < twoTable[j].sum
	})

	// STEP 5: Remove duplicate sums while preserving indices
	// Different pairs of pyramidal numbers might sum to the same value
	// We keep just one instance of each sum for the binary search to work properly.
	if len(twoTable) > 1 {
		uniqueTwoTable := make([]Pair, 0, len(twoTable))
		uniqueTwoTable = append(uniqueTwoTable, twoTable[0])

		for i := 1; i < len(twoTable); i++ {
			if twoTable[i].sum != twoTable[i-1].sum {
				uniqueTwoTable = append(uniqueTwoTable, twoTable[i])
			}
		}

		twoTable = uniqueTwoTable
	}

	// STEP 6: Check if n is a sum of two pyramidal numbers
	// Simply look through our two-table for the largest sum
	for _, pair := range twoTable {
		if pair.sum == n {
			return true, []int{pyrNumbers[pair.idx1], pyrNumbers[pair.idx2]}
		}
	}

	// If we can only use two numbers and did'nt find a representation , return false
	if maxPyramids == 2 {
		return false, nil
	}

	// STEP 7: Check if n can be represented as a sum of three pyramidal numbers
	// For each pyramidal number p, check if (n-p) is in the two-table
	for _, pyr := range pyrNumbers {
		if pyr > n {
			break
		}

		// Calculate what we need to find in the two-table
		target := n - pyr

		// Use binary search to efficiently check is the target is in the two-table
		left, right := 0, len(twoTable)-1

		for left <= right {
			mid := left + (right-left)/2
			if twoTable[mid].sum == target {
				// Found a reprsentation, Return the three numbers
				return true, []int{pyr, pyrNumbers[twoTable[mid].idx1], pyrNumbers[twoTable[mid].idx2]}
			} else if twoTable[mid].sum < target {
				left = mid + 1
			} else {
				right = mid - 1
			}
		}
	}

	// If we can only use three numbers and did'nt find a representation, return false
	if maxPyramids == 3 {
		return false, nil
	}

	// STEP 8: Check if n can be represented as a sum of four pyramidal numbers
	// For each pair-sum in the two-table, check if (n-pair.sum) is also in the two table
	for _, pair := range twoTable {
		if pair.sum > n {
			break
		}

		target := n - pair.sum

		// Use binary search to effiiciently check if target is in the two-table
		left, right := 0, len(twoTable)-1

		for left <= right {
			mid := left + (right-left)/2
			if twoTable[mid].sum == target {
				return true, []int{
					pyrNumbers[pair.idx1],
					pyrNumbers[pair.idx2],
					pyrNumbers[twoTable[mid].idx1],
					pyrNumbers[twoTable[mid].idx2],
				}
			} else if twoTable[mid].sum < target {
				left = mid + 1
			} else {
				right = mid - 1
			}
		}
	}

	// If we can only use four numbers and did'nt find a representation, return false
	if maxPyramids == 4 {
		return false, nil
	}

	// STEP 9: Check if n can be represented as a sum of five pyramidal numbers
	// For each pyramidal number p, try to represent (n-p) as a sum of four pyramidal numbers
	for _, pyr := range pyrNumbers {
		if pyr > n {
			break
		}

		target := n - pyr

		// Try to make this target with four numbers by checking pairs
		for _, pair := range twoTable {
			if pair.sum > target {
				break
			}

			// Calculate what's left after using this pair
			subTarget := target - pair.sum

			left, right := 0, len(twoTable)-1

			for left <= right {
				mid := left + (right-left)/2

				if twoTable[mid].sum == subTarget {
					return true, []int{
						pyrNumbers[pair.idx1],
						pyrNumbers[pair.idx2],
						pyrNumbers[twoTable[mid].idx1],
						pyrNumbers[twoTable[mid].idx2],
					}
				} else if twoTable[mid].sum < target {
					left = mid + 1
				} else {
					right = mid - 1
				}
			}
		}
	}

	return false, nil
}

func Main_Pyramid_Number_Conjucture() {
	// Example 1: Test a single number
	n := 34
	pyramidNumbers := GeneratePyramidalNumbers(n)
	isRepresentable, representation := IsRepresentable(n, 5, pyramidNumbers)

	if isRepresentable {
		fmt.Printf("%d can be represented as: %v\n", n, representation)
	} else {
		fmt.Printf("%d cannot be represented using 5 or fewer square pyramidal numbers\n", n)
	}

	// Example 2: Verify the conjecture for a range of numbers
	// fmt.Println("\nVerifying conjecture for numbers 1-50:")
	// counterexamples := VerifyConjectureRange(1, 50, 5)

	// if len(counterexamples) == 0 {
	// 	fmt.Println("No counterexamples found in the range 1-50.")
	// } else {
	// 	fmt.Printf("Counterexamples found: %v\n", counterexamples)
	// }
}
