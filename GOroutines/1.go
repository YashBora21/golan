/*
A goroutine is a lightweight thread of execution managed by the Go runtime that lets your program run multiple tasks concurrently (at the same time).
You turn any normal function call into a goroutine simply by putting the go keyword in front of it.

1. Why Goroutines Are Special (vs. OS Threads)

Traditional operating system (OS) threads are heavy—creating thousands of them eats up gigabytes of RAM and slows down CPU switching. Goroutines solve this:

Feature	OS Thread	Goroutine
Memory Footprint	~1 MB to 2 MB fixed stack	Starts at just 2 KB (grows/shrinks dynamically)
Managed By	Operating System Kernel	Go Runtime Scheduler (in user space)
Creation & Switching	Slow (requires expensive OS syscalls)	Extremely fast (nanoseconds)
Scale	A few thousand threads	Hundreds of thousands or millions on one machine
*/
package main

import (
	"fmt"
	"time"
)

func task(id int) {
	fmt.Println("doing the task id is:", id)

}
func main() {
	for i := 0; i <= 10; i++ { //it is do in blocking way one by one
		task(i)
	}
	for i := 0; i <= 10; i++ { //it is do in as per you cores way in parallel multitherading
		//	go task(i) //id is running concurrently support multitherading

		go func(i int) {
			fmt.Println(i)
		}(i)
	}

	time.Sleep(time.Second * 2)
}
