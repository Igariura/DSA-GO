package main

import "fmt"

func main() {
	arr := []int{5, 2, 8, 1, 9}

	fmt.Println("Before:", arr)

	// Bubble sort
	n := len(arr)
	for i := 0; i < n; i++ {
		for j := 0; j < n-1; j++ {
			if arr[j] > arr[j+1] {
				// Swap
				arr[j], arr[j+1] = arr[j+1], arr[j]
			}
		}
	}

	fmt.Println("After:", arr)
}
