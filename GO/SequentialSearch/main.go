package main

import "fmt"

func main() {
	// definir o array
	numbers := [10]int{4, 78, 12, 3, 65, 21, 34, 77, 98, 11}
	target := 11
	res := sequentialSearch(numbers, target)
	fmt.Println(res)

}

func sequentialSearch(v [10]int, k int) int {
	i := len(v)
	for n := 0; n < i; n++ {
		if v[n] == k {
			return n
		}
	}
	return -1
}
