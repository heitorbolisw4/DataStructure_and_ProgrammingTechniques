package main

import (
	"fmt"
)

func binarySearch(arr []int, k int) int {
	start := 0
	end := len(arr) - 1
	var center int

	for start <= end {
		center = start + (end-start)/2
		if k == arr[center] {
			return center
		} else if k > center {
			start = center + 1
		} else {
			end = center - 1

		}
	}
	return -1

}

func main() {
	arr := []int{3, 4, 11, 12, 21, 34, 65, 77, 78, 98}
	target := 770

	res := binarySearch(arr, target)

	if res != -1 {
		fmt.Println("Index:", res)
	} else {
		fmt.Println("Not found")
	}

}
