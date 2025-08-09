package algorithmns

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
)

const MAX_STUDENT = 1000

func TheTrip() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		// Read number of students
		scanner.Scan()
		n, _ := strconv.Atoi(scanner.Text())

		if n == 0 {
			break
		}

		studentSpent := make([]float64, MAX_STUDENT)

		// Track money that needs to be given and received
		totalHigh := 0.0
		totalLow := 0.0

		// Read each student's expenses
		for i := 0; i < n; i++ {
			scanner.Scan()
			studentSpent[i], _ = strconv.ParseFloat(scanner.Text(), 64)
		}

		// Caclulate the sum of all expenses
		sum := 0.0
		for i := 0; i < n; i++ {
			sum += studentSpent[i]
		}

		// Calculate the average amount per student
		avg := sum / float64(n)

		// Calculate how much money needs to be exchanged
		for i := 0; i < n; i++ {
			// Calculate the difference from average for this student
			res := studentSpent[i] - avg

			if res >= 0 {
				// If student spent more than average, they need to receive money
				// Floor is used to ensure we dont exchange fractions of cents
				totalHigh += math.Floor(res*100) / 100
			} else {
				// If student spent less than average, they need to give money
				// Ceil is used to ensure we dont exchange fractions of cents
				totalLow += math.Ceil(-res*100) / 100
			}
		}

		// The answer is the maximum of totalHigh and totalLow
		// This accounts for rounding errors and ensures  we get the minimhm exchange amount
		exchangeAmount := math.Max(totalHigh, totalLow)

		fmt.Printf("$%.2f\n", exchangeAmount)

		// Reset for next test case
		totalHigh = 0.0
		totalLow = 0.0
	}
}
