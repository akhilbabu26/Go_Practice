// Insertion Sort: Builds the sorted array one item at a time by inserting each element into its proper position among previously sorted items. 
// Fast on small or nearly sorted arrays.

package main

import "fmt"

// InsertionSort sorts a slice of integers in ascending order.
func InsertionSort(arr []int) []int {
	n := len(arr)
	sorted := make([]int, n)
	copy(sorted, arr)

	for i := 1; i < n; i++ {
		key := sorted[i]
		j := i - 1

		// Shift elements greater than key one position to the right
		for j >= 0 && sorted[j] > key {
			sorted[j+1] = sorted[j]
			j--
		}
		sorted[j+1] = key
	}

	return sorted
}

func main() {
	nums := []int{12, 11, 13, 5, 6}
	fmt.Println("Original:", nums)

	result := InsertionSort(nums)
	fmt.Println("Sorted:  ", result)
}