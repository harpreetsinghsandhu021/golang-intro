package algorithmns

import (
	"fmt"
	"math"
	"math/rand"
)

// Represents a 2D point with x and y coordinates
type Point struct {
	x, y    float64 // coordinates in 2D space
	id      int     // unique identifier for the point
	visited bool    // flag to track if the point has been visited
}

// Calculates the euclidean distance bw two points
// Uses the formula sqrt((x2-x1)^2 + (y2-y1)^2)
func distance(p1, p2 Point) float64 {
	dx := p1.x - p2.x
	dy := p1.y - p2.y
	return math.Sqrt(dx*dx + dy*dy)
}

// Implements the Nearest Neighbour algorithmn for TSP.
// Input: A Slice of Points representing coordinates in a 2D space
// Output: A tour(path) represented as a sequence of points.
func NearestNeighbour(points []Point) []int {
	n := len(points)
	if n == 0 {
		return nil
	}

	// Create a working copy of points to track visited status
	// This prevents modifying the original data
	workingPoints := make([]Point, n)
	copy(workingPoints, points)

	// Pick an initial point p0
	currentIdx := 0
	workingPoints[currentIdx].visited = true

	// Stores the path as indices of the original points
	// The size is n+1 to include the return to the starting point
	path := make([]int, n+1)
	path[0] = workingPoints[currentIdx].id

	// Iterate until all points are visited
	for i := 1; i < n; i++ {
		nextIdx := -1
		minDist := math.Inf(1) // Initialize with positive infinity

		// Find the closest unvisited point to the current point
		// This is am O(n) search through all remaining unvisited points
		for j := 0; j < n; j++ {
			if !workingPoints[j].visited {
				// Calculate distance bw current point and candidate point
				dist := distance(workingPoints[currentIdx], workingPoints[j])

				// Update if this is the closest unvisited point so far
				if dist < minDist {
					minDist = dist
					nextIdx = j
				}
			}
		}

		// Mark the nearest point as visited and make it the new current point
		currentIdx = nextIdx
		workingPoints[currentIdx].visited = true

		// Add the point to our tour path
		path[i] = workingPoints[currentIdx].id
	}

	// Return to the starting point to complete the tour
	path[n] = path[0]
	return path
}

func MainNearestNeighbour() {
	// Example usage with randomly generated points
	n := 10 // Number of points
	points := make([]Point, n)

	// Generate random points in a 100x100 grid
	for i := 0; i < n; i++ {
		points[i] = Point{
			x:  rand.Float64() * 100, // Random x-coordinate between 0 and 100
			y:  rand.Float64() * 100, // Random y-coordinate between 0 and 100
			id: i,                    // Assign the index as the point ID
		}
	}

	// Run the Nearest Neighbor algorithm
	path := NearestNeighbour(points)

	// Print the resulting path
	fmt.Println("Nearest Neighbor path:")
	for i, pointIdx := range path {
		if i < len(path)-1 {
			fmt.Printf("Step %d: Visit Point %d (%.2f, %.2f)\n",
				i, pointIdx, points[pointIdx].x, points[pointIdx].y)
		} else {
			fmt.Printf("Step %d: Return to Point %d (%.2f, %.2f)\n",
				i, pointIdx, points[pointIdx].x, points[pointIdx].y)
		}
	}

}

// # Visualization of Nearest Neighbor Path
// Here's a visualization of the Nearest Neighbor path based on the following coordinates:
// Nearest Neighbor path:
// Step 0: Visit Point 0 (26.85, 22.00)
// Step 1: Visit Point 3 (22.57, 32.47)
// Step 2: Visit Point 8 (13.65, 9.11)
// Step 3: Visit Point 6 (5.28, 0.70)
// Step 4: Visit Point 1 (50.74, 35.74)
// Step 5: Visit Point 2 (51.11, 47.31)
// Step 6: Visit Point 4 (56.59, 60.42)
// Step 7: Visit Point 9 (21.84, 63.20)
// Step 8: Visit Point 7 (23.26, 87.31)
// Step 9: Visit Point 5 (8.68, 91.71)
// Step 10: Return to Point 0 (26.85, 22.00)

//                   (5) 8.68,91.71
//                      o
//                     /
//                    /
//     (7) 23.26,87.31
//          o
//           \
//            \
//             \
//         (9) 21.84,63.20
//             o
//              \
//               \               (4) 56.59,60.42
//                \               o
//                 \             /
//                  \           /
//                   \         /
//                    \       /
//                 (2) 51.11,47.31
//                       o
//                      /
//                     /
//                    /
//             (1) 50.74,35.74
//                 o
//                /\
//               /  \
//              /    \
//  (0) 26.85,22.00    \
//       o----------o   \
//       |        (3) 22.57,32.47
//       |
//       |
//       |
//       |
//    (8) 13.65,9.11
//       o
//        \
//         \
//          o
//         (6) 5.28,0.70

// 2D Coordinate Visualization
// 100 |
//     |
//  90 |                  o (5)
//     |              o (7)
//  80 |
//     |
//  70 |
//     |          o (9)
//  60 |                      o (4)
//     |
//  50 |                  o (2)
//     |
//  40 |                  o (1)
//     |          o (3)
//  30 |      o (0)
//     |
//  20 |
//     |  o (8)
//  10 |
//     |o (6)
//   0 +--+--+--+--+--+--+--+--+--+--+
//     0  10 20 30 40 50 60 70 80 90 100
