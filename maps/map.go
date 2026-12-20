package main

import (
	"fmt"
	"maps"
)

func main() {
	//creating a map

	m := make(map[int]int)
	m[1] = 10
	m[2] = 20
	m[3] = 30
	fmt.Println(m)
	fmt.Println(m[1])
	// if key not exist in the map it return zerod value of the type of value in the map
	fmt.Println(m[4])
	fmt.Println(len(m))
	delete(m, 2)
	fmt.Println(m)

	//without make map

	mp := map[int]string{1: "one", 2: "two", 3: "three"}
	fmt.Println(mp)

	v, ok := mp[3]
	if ok {
		fmt.Println("Key exists", v)
	} else {
		fmt.Println("Key does not exist")
	}

	m1 := map[string]int{"a": 1, "b": 2, "c": 3}
	m2 := map[string]int{"a": 1, "b": 2, "c": 3}
	fmt.Println(maps.Equal(m1, m2)) // it will give error because map is not comparable in go

}
