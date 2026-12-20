package main

import "fmt"

func main() {
	//int
	fmt.Println(1 + 1)
	fmt.Println("hi i am yash")
	fmt.Println("true")
	fmt.Println(10.6)
	var name string = "yash"
	//if you not use you have to delete else give error

	fmt.Println(name)
	//automatically assign the type of variable
	var yash = "golang"
	fmt.Println(yash)

	var a, b, c = 1, 2, 3
	fmt.Println(a, b, c)

	var age int = 20
	fmt.Println(age)

	var height = 19
	fmt.Println(height)

	var isAdmin bool = true
	fmt.Println(isAdmin)
	//short hand declaration
	caste := "jain"
	fmt.Print(caste)

	// stiuation if  when you need use variable only defin  and use next
	var price float64
	price = 100.50
	fmt.Println(price)
	fmt.Print("price is ", price)
}
