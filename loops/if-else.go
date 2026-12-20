package main

import "fmt"

func main() {
	//age := 88
	//if age >= 18 && age <= 65 {
	//		fmt.Println("You are eligible to vote")
	//	} else if age > 66 {
	//		fmt.Println("You are too old to vote")
	//	} else {
	//		fmt.Println("You are not eligible to vote")
	//	}
	// varaible declare in if direct
	if age := 98; age >= 18 && age <= 65 {
		fmt.Println("You are eligible to vote")
	} else if age > 66 {
		fmt.Println("You are too old to vote")
	} else {
		fmt.Println("You are not eligible to vote")
	}

}
