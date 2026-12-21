package main

import (
	"fmt"
	"time"
)

func main() {

	var choice int

	input := "Enter a number between 1 and 3: "
	fmt.Print(input)
	fmt.Scanln(&choice)
	// we not need to use break statement in go switch case because go automatically break the switch case after executing the case
	switch choice {
	case 1:
		fmt.Println("You chose 1")
	case 2:
		fmt.Println("You chose 2")
	case 3:
		fmt.Println("You chose 3")
	default:
		fmt.Println("Invalid choice")
	}

	//multi condition switch
	switch time.Now().Weekday() {
	case time.Monday:
		fmt.Println("Today is Monday")
	case time.Tuesday:
		fmt.Println("Today is Tuesday")
	case time.Wednesday:
		fmt.Println("Today is Wednesday")
	default:
		fmt.Println("Today is not Monday, Tuesday or Wednesday")
	}

	//type switch
	//funtion as argument
	whoami := func(i interface{}) { //it accept anu type of argument
		switch t := i.(type) {
		case int:
			fmt.Println("I am an int")
		case string:
			fmt.Println("I am a string")
		default:
			fmt.Println("I am an unknown type", t)
		}
	}
	whoami(10)
	whoami("Hello, Go!")

}
