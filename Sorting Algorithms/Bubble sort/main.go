// Bubble Sort: Repeatedly steps through the list, compares adjacent elements, and swaps them if they are in the wrong order. 
// Simple, but slow on large datasets.

package main

import "fmt"

// BubbleSort sorts a slice of integers in ascending order.
func BubbleSort(arr []int) []int {
	n := len(arr)
	// Create a copy so the original slice isn't mutated unexpectedly
	sorted := make([]int, n)
	copy(sorted, arr)

	for i := 0; i < n-1; i++ {
		swapped := false

		// After each pass i, the largest i elements are already in place
		for j := 0; j < n-1-i; j++ {
			if sorted[j] > sorted[j+1] {
				sorted[j], sorted[j+1] = sorted[j+1], sorted[j]
				swapped = true
			}
		}

		// If no two elements were swapped in this pass, the slice is sorted
		if !swapped {
			break
		}
	}

	return sorted
}

func main() {
	nums := []int{64, 34, 25, 12, 22, 11, 90}
	fmt.Println("Original:", nums)

	result := BubbleSort(nums)
	fmt.Println("Sorted:  ", result)
}