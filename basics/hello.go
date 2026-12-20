package main // it is a package declaration. Every Go program is made up of packages.
// The main package is a special package that tells the Go compiler that this is an executable program, not a library.4
import "fmt" // it is an import declaration. It tells the Go compiler that we want to use the fmt package, which provides formatted I/O functions.
func main() { // it is a function declaration. Every Go program must have a main function.
	fmt.Println("hello world") // it is a function call. It calls the Println function from the fmt package, which prints the string "hello world" to the console.
}
