// Heap Sort: Converts the array into a binary heap structure and repeatedly extracts the maximum (or minimum) element. 
// Uses $O(1)$ extra space and guarantees $O(n \log n)$ time.

package main

import "fmt"

// HeapSort sorts a slice of integers in ascending order using a max-heap.
func HeapSort(arr []int) []int {
	n := len(arr)
	sorted := make([]int, n)
	copy(sorted, arr)

	// Build a max-heap starting from the last non-leaf node
	for i := n/2 - 1; i >= 0; i-- {
		heapify(sorted, n, i)
	}

	// Extract elements from the heap one by one
	for i := n - 1; i > 0; i-- {
		// Move current root (largest element) to the end
		sorted[0], sorted[i] = sorted[i], sorted[0]

		// Restore max-heap property on the reduced heap
		heapify(sorted, i, 0)
	}

	return sorted
}

func heapify(arr []int, heapSize, rootIdx int) {
	largest := rootIdx
	left := 2*rootIdx + 1
	right := 2*rootIdx + 2

	if left < heapSize && arr[left] > arr[largest] {
		largest = left
	}

	if right < heapSize && arr[right] > arr[largest] {
		largest = right
	}

	if largest != rootIdx {
		arr[rootIdx], arr[largest] = arr[largest], arr[rootIdx]
		heapify(arr, heapSize, largest)
	}
}

func main() {
	nums := []int{12, 11, 13, 5, 6, 7}
	fmt.Println("Original:", nums)

	result := HeapSort(nums)
	fmt.Println("Sorted:  ", result)
}