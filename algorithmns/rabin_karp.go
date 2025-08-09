package algorithmns

import "fmt"

// Searches for all occurences of pattern in text.
func rabinKarpAlgo(pattern, text string, q int) {
	m := len(pattern)
	n := len(text)
	d := m + n // Using combined length as base value

	// Calculate h = d^(m-1) % q
	// This value will be used to remove the leading character when sliding
	// the window
	h := 1
	for i := 0; i < m-1; i++ {
		h = (h * d) % q
	}

	// Calculate hash values for pattern and the first window of text
	// The hash is computed using the Horner's rule:
	// hash = (str[0] + d*str[1] + d^2*str[2] + ... + d^(m-1)*str[m-1] % q)
	hashP, hashT := 0, 0
	for i := 0; i < m; i++ {
		hashP = (int(pattern[i]) + d*hashP) % q // Building the pattern hash
		hashT = (int(text[i]) + d*hashT) % q    // Building the hash for the first text
	}

	// Slide the pattern over text one by one
	for i := 0; i <= n-m; i++ {
		// If hash values match, it's a potential match
		// (Different strings can have the same hash - known as a collision)
		if hashP == hashT {
			// Even when hashes match, we need to verify character by character
			// to avoid false positives due to hash collisions
			match := true
			for j := 0; j < m; j++ {
				if text[i+j] != pattern[j] {
					match = false
					break
				}
			}

			// If all characters matched, we found a true occurence
			if match {
				fmt.Printf("Pattern found at index: %d\n", i)
			}
		}

		// Calculate hash for next window by removing the first character
		// of current window and adding the next character
		if i < n-m {
			// Formula for rolling hash:
			// 1. Remove contribution of text[i]: hashT - text[i]*h
			// 2. Shift remaining hash by multiplying with d: d * (hashT - text[i]*h)
			// 3. Add contribution of new character text[i+m]
			// 4. Take modulo q to keep the hash value manageable
			hashT = (d*(hashT-int(text[i])*h) + int(text[i+m])) % q

			// In case the hash becomes negative due to modulo operation
			// We add q to make it positive
			if hashT < 0 {
				hashT += q
			}
		}
	}

}

func Main_Rabin_Karp() {
	text := "GEEKS FOR GEEKS"
	pattern := "GEEK"
	q := 101

	rabinKarpAlgo(pattern, text, q)
}

// # Dry Run of Rabin-Karp Algorithm

// Let's trace through the algorithm with:
// - Text: "GEEKS FOR GEEKS"
// - Pattern: "GEEK"
// - q = 101 (prime number for hashing)
// - d = len(pattern) + len(text) = 4 + 14 = 18 (base value for hashing)

// ## Step 1: Initialize variables
// ```
// m = len(pattern) = 4
// n = len(text) = 14
// d = 18
// ```

// ## Step 2: Calculate h = d^(m-1) % q
// h = 1
// For i = 0 to m-2 (0 to 2):
// - i=0: h = (1 * 18) % 101 = 18
// - i=1: h = (18 * 18) % 101 = 324 % 101 = 21
// - i=2: h = (21 * 18) % 101 = 378 % 101 = 75

// So h = 75

// ## Step 3: Calculate initial hash values for pattern and first window of text
// hashP = 0, hashT = 0

// For i = 0 to m-1 (0 to 3):
// - pattern[0] = 'G' (ASCII 71)
//   - hashP = (71 + 18 * 0) % 101 = 71
// - text[0] = 'G' (ASCII 71)
//   - hashT = (71 + 18 * 0) % 101 = 71

// - pattern[1] = 'E' (ASCII 69)
//   - hashP = (69 + 18 * 71) % 101 = (69 + 1278) % 101 = 1347 % 101 = 41
// - text[1] = 'E' (ASCII 69)
//   - hashT = (69 + 18 * 71) % 101 = 41

// - pattern[2] = 'E' (ASCII 69)
//   - hashP = (69 + 18 * 41) % 101 = (69 + 738) % 101 = 807 % 101 = 3
// - text[2] = 'E' (ASCII 69)
//   - hashT = (69 + 18 * 41) % 101 = 3

// - pattern[3] = 'K' (ASCII 75)
//   - hashP = (75 + 18 * 3) % 101 = (75 + 54) % 101 = 129 % 101 = 28
// - text[3] = 'K' (ASCII 75)
//   - hashT = (75 + 18 * 3) % 101 = 28

// So hashP = 28, hashT = 28

// ## Step 4: Start the search
// i = 0:
// - hashP = 28, hashT = 28 (hashes match!)
// - Compare characters:
//   - text[0] = 'G' == pattern[0] = 'G' ✓
//   - text[1] = 'E' == pattern[1] = 'E' ✓
//   - text[2] = 'E' == pattern[2] = 'E' ✓
//   - text[3] = 'K' == pattern[3] = 'K' ✓
// - All characters match, so pattern found at index 0!

// - Calculate hash for next window:
//   - Remove text[0] = 'G' (ASCII 71)
//   - Add text[4] = 'S' (ASCII 83)
//   - hashT = (18 * (28 - 71 * 75) + 83) % 101
//   - hashT = (18 * (28 - 5325) + 83) % 101
//   - hashT = (18 * (-5297) + 83) % 101
//   - hashT = (-95346 + 83) % 101
//   - hashT = -95263 % 101
//   - hashT = -60 (after modulo)
//   - Since hashT < 0, hashT = -60 + 101 = 41

// i = 1:
// - hashP = 28, hashT = 41 (hashes don't match)
// - Calculate hash for next window:
//   - Remove text[1] = 'E' (ASCII 69)
//   - Add text[5] = ' ' (ASCII 32)
//   - hashT = (18 * (41 - 69 * 75) + 32) % 101
//   - hashT = (18 * (41 - 5175) + 32) % 101
//   - hashT = (18 * (-5134) + 32) % 101
//   - hashT = (-92412 + 32) % 101
//   - hashT = -92380 % 101
//   - hashT = -76 (after modulo)
//   - Since hashT < 0, hashT = -76 + 101 = 25

// i = 2 to i = 9: (summarizing since the process is similar)
// - None of the hash values match hashP, so we continue shifting the window

// i = 10:
// - hashT = 28 (recalculated), hashP = 28 (hashes match!)
// - Compare characters:
//   - text[10] = 'G' == pattern[0] = 'G' ✓
//   - text[11] = 'E' == pattern[1] = 'E' ✓
//   - text[12] = 'E' == pattern[2] = 'E' ✓
//   - text[13] = 'K' == pattern[3] = 'K' ✓
// - All characters match, so pattern found at index 10!

// ## Result
// The pattern "GEEK" is found at indices 0 and 10 in the text "GEEKS FOR GEEKS"
