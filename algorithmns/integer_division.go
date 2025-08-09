package algorithmns

import (
	"fmt"
)

func IntegerDivision(dividend, divisor int64) (int64, error) {
	if divisor == 0 {
		return 0, fmt.Errorf("division by zero")
	}

	isNegative := false
	if dividend < 0 {
		dividend = abs(dividend)
		isNegative = !isNegative
	}

	if divisor < 0 {
		divisor = abs(divisor)
		isNegative = !isNegative
	}

	quotient := int64(0)
	power := int64(31) // Start with the highest power for 64-bit integers.

	// Perform division using bit manipulation
	for dividend >= divisor {
		// Find the largest power of 2 such that (divisor << power) <= dividend
		for (divisor << power) > dividend {
			power--
		}

		// Add the current power of 2 to the quotient
		quotient += (1 << power)
		// Subtract (divisor << power) from dividend
		dividend -= (divisor << power)
	}

	if isNegative {
		quotient = -quotient
	}

	return quotient, nil
}

func abs(n int64) int64 {
	if n < 0 {
		return -n
	}

	return n
}
