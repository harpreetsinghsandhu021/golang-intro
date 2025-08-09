package algorithmns

const cacheSize = 1000000

// Array cache for faster lookups compared to a map for known ranges
var cache = make([]int, cacheSize)

func init() {
	// Initialize known values
	cache[1] = 1
	cache[2] = 2
	cache[4] = 3
	cache[8] = 4
	cache[16] = 5
}

func CycleLength(n int) int {
	// If n is within cache range and we've already calculated it
	if n < cacheSize && cache[n] != 0 {
		return cache[n]
	}

	// Calculate the next number in sequence
	var next int
	if n%2 == 0 {
		next = n / 2
	} else {
		next = 3*n + 1
	}

	length := 1 + CycleLength(next)

	if n < cacheSize {
		cache[n] = length
	}

	return length
}
