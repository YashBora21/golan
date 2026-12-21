package main

import "fmt"

func main() {
	var arr [5]int = [5]int{1, 2, 3, 4, 5}
	for i := 0; i < len(arr); i++ {
		println(arr[i])
	}
	fmt.Println(arr)
	fmt.Println("length of array is ", len(arr))
	var bo [4]string
	fmt.Println(bo)

	nums := [3]int{1, 2, 3}
	fmt.Print(nums)

	// multi dimensional array
	var multi [2][3]int = [2][3]int{{1, 2, 3}, {4, 5, 6}}
	fmt.Println(multi)
	// it is fixed size constant time acess and memory allocation is done at compile time

}
