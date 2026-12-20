package main

import "fmt"

func changenum(a *int) {
	*a = 5 //derefercing it
	fmt.Println(*a)
}
func main() {
	a := 1
	changenum(&a)
	fmt.Println("after changing num :", a)

}
