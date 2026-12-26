package main

import (
	"fmt"
	"os"
)

func main() {
	f, err := os.Open("D:\\golan\\files\\exe.txt")
	if err != nil {
		panic(err)
	}
	fileinfor, err := f.Stat()
	if err != nil {
		panic(err)
	}
	fmt.Println("file name is :", fileinfor.Name())
	fmt.Println("file name is :", fileinfor.Mode())

	// reading the file
	defer f.Close()

	buf := make([]byte, fileinfor.Size())

	d, err := f.Read(buf)

	if err != nil {
		panic(err)
	}
	println("data", d, buf)
	for i := 0; i < len(buf); i++ {
		print(string(buf[i]))
	}
	// or it read all data at a time in memory   this is use for small file
	data, err := os.ReadFile("D:\\golan\\files\\exe.txt")
	print("\n", string(data))
	// for large files  folders

	// read folders

	dir, err := os.Open("./")
	if err != nil {
		panic(err)
	}
	defer dir.Close()

	fileinfo, err := dir.ReadDir(-1)
	if err != nil {
		panic(err)
	}
	for _, fi := range fileinfo {
		fmt.Println(fi.Name())
	}

	// creating file

	f2, err := os.Create("exam2.txt")
	if err != nil {
		panic(err)
	}
	defer f2.Close()
	f2.WriteString("hi my name  is yash bora ")
	f2.WriteString("and he is nice man ")
	data2, err := os.ReadFile("exam2.txt")
	if err != nil {
		panic(err)
	}
	print("\n", string(data2))

}
