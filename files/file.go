package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
)

func main() {
	f, err := os.Open("D:\\golan\\files\\exe.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	fileinfor, err := f.Stat()
	if err != nil {
		panic(err)
	}
	fmt.Println("file name is :", fileinfor.Name())
	fmt.Println("file mode is :", fileinfor.Mode())

	// Reading the file
	buf := make([]byte, fileinfor.Size())
	d, err := f.Read(buf)
	if err != nil {
		panic(err)
	}
	fmt.Println("data", d, string(buf))

	// Reading all data at once
	data, err := os.ReadFile("D:\\golan\\files\\exe.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println("\n", string(data))

	// Read folders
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

	// Creating file
	f2, err := os.Create("exam2.txt")
	if err != nil {
		panic(err)
	}
	defer f2.Close()

	f2.WriteString("hi my name is yash bora ")
	f2.WriteString("and he is nice man\n")

	data2, err := os.ReadFile("exam2.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println("\n", string(data2))

	// FIX: Reset file pointer of 'f' back to the start before streaming
	_, err = f.Seek(0, io.SeekStart)
	if err != nil {
		panic(err)
	}

	// Streaming one file into another using bufio
	reader := bufio.NewReader(f)
	writer := bufio.NewWriter(f2)

	for {
		b, err := reader.ReadByte()
		if err != nil {
			if !errors.Is(err, io.EOF) {
				panic(err)
			}
			break
		}
		if err := writer.WriteByte(b); err != nil {
			panic(err)
		}
	}
	writer.Flush()

	data2, err = os.ReadFile("exam2.txt")
	if err != nil {
		panic(err)
	}
	fmt.Println("\nFinal exam2.txt content:\n", string(data2))

	// delete file

	err4 := os.Remove("exam2.txt")
	if err4 != nil {
		panic(err)
	}
}
