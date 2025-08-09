package algorithmns

import "testing"

func TestIntegerDivision(t *testing.T) {
	tests := []struct {
		a, b     int64
		expected int64
		hasError bool
	}{
		{25, 5, 5, false},
		{100, -4, -25, false},
		{7, 2, 3, false},
		{0, 5, 0, false},
		{7, 0, 0, true},
		{-25, -5, 5, false},
	}

	for _, test := range tests {
		result, err := IntegerDivision(test.a, test.b)
		if test.hasError && err == nil {
			t.Errorf("Expected error for inputs %d/%d", test.a, test.b)
		}
		if !test.hasError && result != test.expected {
			t.Errorf("For %d/%d, expected %d but got %d",
				test.a, test.b, test.expected, result)
		}
	}
}

func TestCarryOperations(t *testing.T) {
	tests := []struct {
		m, n     int
		expected string
	}{
		{123, 456, "No carry operation."},
		{555, 555, "3 carry operations."},
		{123, 594, "1 carry operation."},
		{0, 0, "No carry operation."},
	}

	for _, test := range tests {
		result := CarryOperations(test.m, test.n)
		if result != test.expected {
			t.Errorf("For %d + %d, expected %s but got %s",
				test.m, test.n, test.expected, result)
		}
	}
}

func TestWinner(t *testing.T) {
	tests := []struct {
		n        int
		expected string
	}{
		{10, "B"},
		{12, "B"},
		{1000, "A"},
		{6, "A"},
	}

	for _, test := range tests {
		result := Winner(test.n)
		if result != test.expected {
			t.Errorf("For n=%d, expected %s but got %s",
				test.n, test.expected, result)
		}
	}
}
