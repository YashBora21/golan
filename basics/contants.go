package main

import "fmt"

const hari = "hurry up"

func main() {
	const name = "yash"
	// name ="jave" // This will cause a compile error because constants cannot be reassigned
	fmt.Println(name)
	fmt.Println(hari)

	//constants grouping

	const (
		port = 5000
		host = "localhost"
	)
	//we can use the constants in our code just like any other variable, but we cannot change their values once they are set.
	fmt.Println(port)
	fmt.Println(host)
}
