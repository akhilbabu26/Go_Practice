// Selection Sort: Repeatedly finds the minimum element from the unsorted portion and places it at the beginning.

package main

import "fmt"

// SelectionSort sorts a slice of integers in ascending order.
func SelectionSort(arr []int) []int {
	n := len(arr)
	sorted := make([]int, n)
	copy(sorted, arr)

	for i := 0; i < n-1; i++ {
		minIdx := i

		// Find the index of the smallest element in the remaining unsorted portion
		for j := i + 1; j < n; j++ {
			if sorted[j] < sorted[minIdx] {
				minIdx = j
			}
		}

		// Swap the found minimum with the first unsorted element
		if minIdx != i {
			sorted[i], sorted[minIdx] = sorted[minIdx], sorted[i]
		}
	}

	return sorted
}

func main() {
	nums := []int{64, 25, 12, 22, 11}
	fmt.Println("Original:", nums)

	result := SelectionSort(nums)
	fmt.Println("Sorted:  ", result)
}