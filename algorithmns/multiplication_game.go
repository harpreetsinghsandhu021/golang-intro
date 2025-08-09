package algorithmns

// A Multiplication Game” – Programming Challenges 110505, UVA Judge 847.
func Winner(n int) string {
	// true represents player A's turn, false represents player B's turn
	player := true

	// Backtrack from n to 1
	for n > 1 {
		// On player A's turn, divide by 9 (max possible move)
		// On player B's turn, divide by 2 (min possible move)
		divisor := 9
		if !player {
			divisor = 2
		}

		// Calculate quotient and remainder
		quotient := n / divisor
		remainder := n % divisor

		if remainder > 0 {
			quotient++
		}

		n = quotient
		player = !player
	}

	if player {
		return "B"
	}

	return "A"
}
