package algorithmns

import "math"

func IsPerfectSquare(n int) bool {
	if n < 0 {
		return false
	}

	sqrt := math.Sqrt(float64(n))

	return int(sqrt*sqrt) == n
}

// “Light, More Light” – Programming Challenges 110701, UVA Judge 10110.
func CheckBulb(n int) string {
	if IsPerfectSquare(n) {
		return "OFF"
	}

	return "ON"
}
