package algorithmns

import (
	"slices"
)

// Sorts a slice of non-negative integers in-place.
// For Performance, it modifes the input slice directly.
func RadixSort(arr []int) {
	if len(arr) < 2 {
		return
	}

	// Find the maximum number to find the number of digits
	max := slices.Max(arr)

	output := make([]int, len(arr))

	// Perform counting sort on each digit. The exponent (exp) is 10^i where is the current digit number
	for exp := 1; max/exp > 0; exp *= 10 {
		countSort(arr, exp, output)
	}
}

// Sorts the input slice `arr` based on the digit represented by `exp`.
// It uses `output` as a temporary buffer and copies the result back into `arr`.
func countSort(arr []int, exp int, output []int) {
	length := len(arr)
	count := make([]int, 10)

	// Store count of occurences of each digit
	for i := 0; i < length; i++ {
		digit := (arr[i] / exp) % 10
		count[digit]++
	}

	// Change count[i] so that it now contains the actual position of the digit
	// in the output array.
	for i := 1; i < 10; i++ {
		count[i] += count[i-1]
	}

	// Build the output array. We iterate from the end of the input array to ensure the
	// sort is stable.
	for i := length - 1; i >= 0; i-- {
		digit := (arr[i] / exp) % 10
		output[count[digit]-1] = arr[i]
		count[digit]--
	}

	copy(arr, output)
}
