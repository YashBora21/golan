package main

import "fmt"

// it use to iterating over the data structure like array, slice, map, string etc
func main() {

	nums := []int{1, 2, 3, 4, 5, 6}

	var sum int = 0
	for idx, num := range nums {
		fmt.Println(idx)
		sum += num
	}
	fmt.Println(sum)

	m := map[string]string{"yash": "bora", "aditya": "sarse"}

	for k, v := range m {
		fmt.Println(k, v)
	}

	// range on string

	for i, c := range "yash bora" {
		fmt.Println(i, c)
	}
}
