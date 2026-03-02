package main

import (
	"fmt"
	"slices"
)

func main() {
	fmt.Println("Hello, World!")
	fmt.Println(nthBiggest([]int{3, 0, 1, 4, 1, 5, 9, 9, 10, 10}, 3))  // Output: 5
	fmt.Println(nthSmallest([]int{3, 0, 1, 4, 1, 5, 9, 9, 10, 10}, 3)) // Output: 3
}

// finding the nth biggest number in a slice of integers
func nthBiggest(nums []int, n int) int {
	//remove duplicates from the slice
	uniqueNums := slices.Compact(nums)

	//sort the slice in descending order
	slices.Sort(uniqueNums)
	slices.Reverse(uniqueNums)

	return uniqueNums[n-1]
}

// finding the nth smallest number in a slice of integers
func nthSmallest(nums []int, n int) int {
	//remove duplicates from the slice
	uniqueNums := slices.Compact(nums)

	//sort the slice in ascending order
	slices.Sort(uniqueNums)

	return uniqueNums[n-1]
}
