// Merge Sort: Divides the array in half recursively, sorts each half, and merges them back together. 
// Guaranteed $O(n \log n)$ time, though it uses extra memory.

package main

import "fmt"

// MergeSort sorts a slice of integers in ascending order using divide-and-conquer.
func MergeSort(arr []int) []int {
	if len(arr) <= 1 {
		sorted := make([]int, len(arr))
		copy(sorted, arr)
		return sorted
	}

	mid := len(arr) / 2
	left := MergeSort(arr[:mid])
	right := MergeSort(arr[mid:])

	return merge(left, right)
}

func merge(left, right []int) []int {
	merged := make([]int, 0, len(left)+len(right))
	i, j := 0, 0

	for i < len(left) && j < len(right) {
		if left[i] <= right[j] {
			merged = append(merged, left[i])
			i++
		} else {
			merged = append(merged, right[j])
			j++
		}
	}

	merged = append(merged, left[i:]...)
	merged = append(merged, right[j:]...)
	return merged
}

func main() {
	nums := []int{38, 27, 43, 3, 9, 82, 10}
	fmt.Println("Original:", nums)

	result := MergeSort(nums)
	fmt.Println("Sorted:  ", result)
}