package main

import "fmt"

func sum(nums ...int) int {
	total := 0

	for _, num := range nums {
		total += num
	}
	return total
}
func print1(value ...interface{}) {
	fmt.Println(value...)
}

func main() {
	print1(1, 2, 3, 4, 5, "yash") // this is called as variaa dic function all values
	fmt.Println(sum(1, 2, 3, 4, 5, 6))

	nums := []int{3, 4, 5, 6}
	fmt.Println(sum(nums...))
}
