package main

// go only have for loop no while loop
import "fmt"

//while is implemented using for loop
func main() {

	//while loop
	i := 1

	for i <= 10 {
		fmt.Println(i)
		i++
	}
	fmt.Println("while loop is done", i)

	//infinite while loop
	//for {
	//fmt.Println("infinite loop")
	//}
	for i := 0; i <= 10; i += 2 {
		fmt.Println(i)
	}
	//break , continue and goto statement
	for i := 0; i <= 10; i++ {
		if i == 5 {
			fmt.Println("breaking the loop")
			break
		}
		fmt.Println(i)
	}
	//continue statement
	for i := 0; i <= 10; i++ {
		if i == 5 {
			fmt.Println("skipping the iteration")
			continue
		}
		fmt.Println(i)
	}
	//go 1.22 have new fuc called range which is used to iterate over a collection of data like array, slice, map, string etc.
	for i := range 10 {
		fmt.Println(i)
	}

}
