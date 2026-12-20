package main

import "fmt"

func add(a int, b int) int {
	return a + b
}

//multi value func

func getlang() (string, string, string, int) {
	return "golang", "java", "c", 123
}

//in go lang function are firstclass function it can as as variable and as func to func as argumants
func procces(fn func(a int) (int, error)) (int, error) {
	return fn(-1)
}

func just() func(a int) (int, error) {
	return func(a int) (int, error) {
		if a < 0 {
			return 0, fmt.Errorf("negative number not allowed")
		}
		return 1, nil
	}
}

func main() {
	//function body it is main function
	// manyy time in golang we use for  two things  value and error
	fn := func(a int) (int, error) {
		if a < 0 {
			return 0, fmt.Errorf("negative number not allowed")
		}
		return 3, nil
	}
	just1 := just()
	fmt.Println(procces(fn))
	fmt.Println(just1(-3))
	fmt.Println(add(3, 5))
	fmt.Println(getlang())
}
