package main

import (
	"fmt"
)

//it is from go 1.18

func printslice[T int | string](arr []T) { //allow integer and string only  for any type use any (T any)
	for _, i := range arr {
		fmt.Println(i)
	}
}
func printslice1[T comparable, V string](arr []T, name []V) { //it is in interface
	for k, i := range arr {
		fmt.Println(i, name[k])
	}
}

type stack[T any] struct {
	element []T
}

func main() {
	printslice([]int{1, 2, 4})
	id := []int{1, 2, 4}
	name := []string{"yash", "harsh", "jay"}
	printslice1(id, name)
	printslice([]string{"yash", "harsh", "jay"})
	stack1 := stack[int]{element: []int{1, 2, 3}}
	stack2 := stack[string]{element: []string{"yash", "harsh", "jay"}}
	fmt.Println(stack1, stack2)
	//printslice([]bool{true, false, false})//for this it give error
}
