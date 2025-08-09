package main

import (
	"fmt"
	"practise/algorithmns"
)

func main() {
	// TestDeletion()
	// fmt.Println(bytes.Count([]byte("five"), []byte("")))
	// u := uint64(1) + (1 << 63)
	// fmt.Println(u)

	// i, j := 42, 2701

	// p := &i
	// fmt.Println(*p)
	// *p = 21
	// fmt.Println(i)

	// p = &j
	// *p = *p / 37
	// fmt.Println(j)

	// var b strings.Builder
	// for i := 3; i >= 1; i-- {
	// 	fmt.Fprintf(&b, "%d...", i)
	// }
	// b.WriteString("ignition")
	// fmt.Println(b.String())

	// complexDeferExample()

	// algorithmns.MainNearestNeighbour()
	// fmt.Println(algorithmns.Division(-10, 3)) // Expected: -3
	// fmt.Println(algorithmns.Division(10, -3)) // Expected: -3
	// fmt.Println(algorithmns.Division(10, 2))  // Expected: 5
	// fmt.Println(algorithmns.Division(60, 6))  // Expected: 10

	// fmt.Println("Enter a positive integer:")
	// scanner := bufio.NewScanner(os.Stdin)
	// scanner.Scan()

	// n, err := strconv.Atoi(scanner.Text())
	// if err != nil {
	// 	fmt.Println("Invalid input")
	// 	return
	// }

	// result := algorithmns.CalcCycleLength(n)
	// fmt.Println("Cycle Length:", result)

	// algorithmns.TheTrip()

	// algorithmns.Main_Rabin_Karp()

	// fmt.Println("Tree 1")
	// fmt.Println()

	// tree := algorithmns.NewTree(10)
	// tree.Insert(5)
	// tree.Insert(15)
	// tree.Insert(3)
	// tree.Insert(7)
	// fmt.Println(tree.Visualize())

	// fmt.Println()
	// fmt.Println("------------")
	// fmt.Println("Tree 2")
	// fmt.Println()

	// second_tree := algorithmns.NewTree(100)
	// second_tree.Insert(56)
	// second_tree.Insert(115)
	// second_tree.Insert(39)
	// second_tree.Insert(71)
	// second_tree.Insert(188)
	// second_tree.Insert(90)
	// second_tree.Insert(68)
	// second_tree.Insert(104)
	// fmt.Println(second_tree.Visualize())

	// fmt.Println()
	// fmt.Println("------------")
	// fmt.Println("Merged Tree")
	// fmt.Println()

	// mergedTree := algorithmns.MergeTrees(tree, second_tree)
	// fmt.Println(mergedTree.Visualize())

	// // -----
	// fmt.Println()
	// fmt.Println("--------------------------------")
	// fmt.Println("--------------------------------")
	// fmt.Println()

	// fmt.Println("Tree 1")
	// fmt.Println()

	// tree1 := algorithmns.NewTree(3)
	// tree1.Insert(1)
	// tree1.Insert(5)
	// fmt.Println(tree1.Visualize())

	// fmt.Println()
	// fmt.Println("------------")
	// fmt.Println("Tree 2")
	// fmt.Println()

	// tree2 := algorithmns.NewTree(8)
	// tree2.Insert(6)
	// tree2.Insert(9)
	// fmt.Println(tree2.Visualize())

	// fmt.Println()
	// fmt.Println("------------")
	// fmt.Println("Merged Tree")
	// fmt.Println()

	// mergedTree2 := algorithmns.MergeTrees(tree1, tree2)
	// fmt.Println(mergedTree2.Visualize())

	// weights := []float64{0.2, 0.5, 0.4, 0.7, 0.1, 0.3, 0.8}
	// weights := []float64{0.5, 0.5, 0.3, 0.7, 0.2, 0.8}
	// weights := []float64{0.1, 0.1, 0.2, 0.2, 0.1, 0.1, 0.2, 0.2, 0.1, 0.1}
	// weights := []float64{0.4, 0.3, 0.5, 0.2, 0.6, 0.1, 0.3, 0.5}
	// binCount := algorithmns.BestFitBinPacking(weights)
	// fmt.Printf("Number of bins required: %d\n", binCount)

	// tree := algorithmns.NewAVLTree()
	// tree.Insert(10)
	// tree.Insert(20)
	// tree.Insert(30)
	// algorithmns.PrintAVLTree(tree.Root, 0)

	// algorithmns.CarryOperations(123, 594)

	arr := []int{170, 45, 75, 90, 802, 24, 2, 6}

	fmt.Println("Original array:", arr)

	// The RadixSort function sorts the slice in-place.
	algorithmns.RadixSort(arr)

	fmt.Println("Sorted array:  ", arr)
}
