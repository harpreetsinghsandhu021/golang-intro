package algorithmns

// Conjecture sequence

var memo = make(map[int]int)

func CalcCycleLength(n int) int {
	if n == 1 {
		return 1
	}

	// Check if we've already calculated this value
	if length, exists := memo[n]; exists {
		return length
	}

	var next int
	if n%2 == 0 {
		// Even: divide by 2
		next = n / 2
	} else {
		// Odd: multiply by 3 and add 1
		next = 3*n + 1
	}

	// Calculate the cycle length recursively
	length := 1 + CalcCycleLength(next)

	// Store the result
	memo[n] = length
	return length

}
