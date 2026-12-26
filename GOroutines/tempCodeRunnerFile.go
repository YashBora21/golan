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
	"sync"
)

func task(id int, w *sync.WaitGroup) {
	defer w.Done() //it run after function complete its working

	fmt.Println("doing the task id is:", id)

}
func main() {
	var wq sync.WaitGroup
	for i := 0; i <= 10; i++ { //it is do in blocking way one by one
		task(i)
	}
	for i := 0; i <= 10; i++ { //it is do in as per you cores way in parallel multitherading
		wq.Add(1)       //it is work as counter
		go task(i, &wq) //id is running concurrently support multitherading

	}
	wq.Wait()

	//to avoid sleep to snycronize it we use waitgroups
}
