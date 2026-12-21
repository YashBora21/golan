package main

import (
	"fmt"
	"slices"
)

// slice are the dynamic array in go
// most used conceot had bult in methods
func main() {
	//unintialized slice is nil mean null
	var nums []int
	fmt.Println(nums)
	var arr = make([]int, 0, 5) // it is not nil slice it is a slice with length 0 and capacity 5
	//capacity is the maximum number of elements that can be stored in the slice without allocating more memory
	fmt.Println(cap(arr))

	fmt.Println(arr)
	arr = append(arr, 1, 2, 3, 4, 5, 4, 5, 3)
	fmt.Println(arr)
	fmt.Println(cap(arr))

	//copying slice
	var arr1 = []int{1, 2, 3, 4, 5}
	var arr2 = make([]int, len(arr1))
	arr1 = append(arr1, 6, 7, 8, 9, 10)
	copy(arr2, arr1)
	fmt.Println(arr1)
	fmt.Println(arr2)

	//slice
	fmt.Println((arr1[0:9]))
	fmt.Println(len(arr1))
	fmt.Println(cap(arr1))

	// multi dimensional slice
	var multi = [][]int{{1, 2, 3}, {4, 5, 6}}
	fmt.Println(multi)
	//method
	fmt.Println(slices.Equal(arr1, arr2))
}
