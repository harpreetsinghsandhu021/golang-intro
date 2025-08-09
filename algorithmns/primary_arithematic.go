package algorithmns

import "fmt"

// Primary Arithmetic” – Programming Challenges 110501, UVA Judge 10035
func CarryOperations(m, n int) string {
	carry := 0
	carryCount := 0

	for m > 0 || n > 0 {
		carry = (m%10 + n%10 + carry) / 10
		m /= 10
		n /= 10
		if carry > 0 {
			carryCount++
		}
	}

	if carryCount == 0 {
		return "No carry operation."
	} else if carryCount == 1 {
		return "1 carry operation."
	}

	return fmt.Sprintf("%d carry operations.", carryCount)
}
