// Quick Sort: Picks a pivot element, partitions the array into elements smaller and larger than the pivot, and sorts the partitions recursively. 
// Often the fastest in practice, with a worst case of $O(n^2)$.

package main

import "fmt"

// QuickSort sorts a slice of integers in ascending order using divide-and-conquer.
func QuickSort(arr []int) []int {
	sorted := make([]int, len(arr))
	copy(sorted, arr)

	quickSortInPlace(sorted, 0, len(sorted)-1)
	return sorted
}

func quickSortInPlace(arr []int, low, high int) {
	if low >= high {
		return
	}

	pivotIdx := partition(arr, low, high)
	quickSortInPlace(arr, low, pivotIdx-1)
	quickSortInPlace(arr, pivotIdx+1, high)
}

func partition(arr []int, low, high int) int {
	pivot := arr[high]
	i := low - 1

	for j := low; j < high; j++ {
		if arr[j] <= pivot {
			i++
			arr[i], arr[j] = arr[j], arr[i]
		}
	}

	arr[i+1], arr[high] = arr[high], arr[i+1]
	return i + 1
}

func main() {
	nums := []int{10, 7, 8, 9, 1, 5}
	fmt.Println("Original:", nums)

	result := QuickSort(nums)
	fmt.Println("Sorted:  ", result)
}