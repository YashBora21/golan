package main

import (
	"fmt"
	"math/rand"
	"time"
)

/*
A channel (chan) in Go is a typed pipe that lets goroutines safely send and receive data with each other.
Go follows a famous concurrency rule: "Do not communicate by sharing memory; instead, share memory by communicating." Channels are how you do that.

1. The 3 Basic Operations

You use the <- arrow operator to show which way data is flowing:
• Create a channel: ch := make(chan string)
• Send data into channel: ch <- "hello" (arrow points into the channel)
• Receive data from channel: msg := <-ch (arrow points out of the channel)
*/
func take(num chan int) {
	for num := range num {
		fmt.Println("processing process", num)
		time.Sleep(time.Second)
	}
}

/*
A buffered channel is a channel with a built-in queue (storage capacity) that can hold a fixed number of values before blocking the sender.
You create one by passing a second argument—the capacity—to make:
go
ch := make(chan string, 3) // Can hold up to 3 strings in its queue
Use code with caution.

How It Works (The Mailbox Analogy)

Think of a buffered channel like a mailbox with 3 slots:
1. Sending (ch <- val): You can drop up to 3 letters into the mailbox and walk away immediately without waiting for anyone to pick them up. You only have to wait (block) if all 3 slots are full.
2. Receiving (<-ch): Anyone checking the mailbox grabs the oldest letter first (FIFO — First In, First Out). They only have to wait (block) if the mailbox is empty.
*/
func task(done chan bool) {
	defer func() {
		done <- true
	}()
	fmt.Println("task processing is")

} // to provide typesafety to  make recively only or send only channnel by func sendemail(email <-chan string send only, done chan<- bool  recive only )
func sendemail(email chan string, done chan bool) {
	defer func() {
		done <- true
	}()
	for email := range email {
		fmt.Println("Sending email to ...", email)
		time.Sleep(time.Millisecond * 30)
	}

}
func main() {

	//buffering for email queue system

	email := make(chan string, 100) //type and size
	done1 := make(chan bool)
	/*email <- "yash@eaxmple.com"
	email <- "yash3@eaxmple.com"
	email <- "yash4@eaxmple.com"
	email <- "yash5@eaxmple.com"


	fmt.Println(<-email)
	fmt.Println(<-email)
	fmt.Println(<-email)
	fmt.Println(<-email) */ // buffer could not cause deadloc
	go sendemail(email, done1)
	for i := 0; i <= 100; i++ {
		email <- fmt.Sprintf("%d@example.com", i)
	}
	close(email) // Signal that all emails are queued
	<-done1
	done := make(chan bool)
	go task(done)
	<-done
	num := make(chan int)
	go take(num)
	for {
		num <- rand.Intn(100)
	}

	message := make(chan string)

	//	message <- "yash is here it roar" //it is blocking unitl the second side is not reciving
	go func() {
		message <- "yash is here it roar"
	}()
	msg := <-message // without go routine it cause deadlock
	fmt.Println(msg)
}

/*

1. Collecting Results from Concurrent Tasks (API / DB Calls)

When you fetch data from multiple sources simultaneously (like calling two APIs at once), a channel brings the results back to main safely without needing sync.WaitGroup or mutexes.
go
package main

import (
	"fmt"
	"time"
)

func fetchUser(ch chan string) {
	time.Sleep(100 * time.Millisecond)
	ch <- "User: Yash" // Send result into channel
}

func fetchOrders(ch chan string) {
	time.Sleep(150 * time.Millisecond)
	ch <- "Orders: 5 items"
}

func main() {
	ch := make(chan string)

	go fetchUser(ch)
	go fetchOrders(ch)

	// Blocks until both results arrive (runs in ~150ms total instead of 250ms)
	fmt.Println(<-ch)
	fmt.Println(<-ch)
}
Use code with caution.

2. Worker Pools (Rate-Limiting Background Jobs)

Instead of spawning 10,000 goroutines at once and crashing your server, you create a job queue channel and a fixed number of worker goroutines (e.g., 3 workers processing 100 emails or orders).
go
package main

import (
	"fmt"
	"sync"
)

func worker(id int, jobs <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs { // Automatically stops when 'jobs' channel is closed
		fmt.Printf("Worker %d processed order #%d\n", id, job)
	}
}

func main() {
	jobs := make(chan int, 5)
	var wg sync.WaitGroup

	// Start 2 fixed workers
	for w := 1; w <= 2; w++ {
		wg.Add(1)
		go worker(w, jobs, &wg)
	}

	// Send 5 jobs into the queue
	for j := 1; j <= 5; j++ {
		jobs <- j
	}
	close(jobs) // Signal workers that no more jobs are coming

	wg.Wait()
}
Use code with caution.

3. Timeouts & Cancellation (select Statement)

In web servers and microservices, you cannot wait forever for a slow database or third-party payment gateway. Combining channels with select and time.After enforces strict timeouts.
go
package main

import (
	"fmt"
	"time"
)

func callPaymentGateway(ch chan string) {
	time.Sleep(2 * time.Second) // Simulate slow API
	ch <- "Payment Successful"
}

func main() {
	ch := make(chan string)
	go callPaymentGateway(ch)

	select {
	case res := <-ch:
		fmt.Println(res)
	case <-time.After(500 * time.Millisecond):
		fmt.Println("Error: Payment gateway timed out!")
	}
}
Use code with caution.

4. Pipelines (Streaming Data Processing)

Channels act like Unix pipes (|), letting one goroutine generate data, a second goroutine transform/filter it, and a third save or print it—without loading huge files into RAM all at once.
• Stage 1 (generate): Reads rows from a CSV/DB and sends them to chan1.
• Stage 2 (process): Reads from chan1, calculates totals, and sends to chan2.
• Stage 3 (save): Reads from chan2 and writes results.

5. Signaling & Event Notification (chan struct{})

When you don't need to send actual data—just a signal like "stop now" or "server is ready"—Go developers use chan struct{} because an empty struct uses 0 bytes of memory.
go
done := make(chan struct{})

go func() {
	// Do background cleanup...
	close(done) // Closing broadcasts the signal to anyone waiting on <-done
}()

<-done // Wait until signaled
Use code with caution.
*/
