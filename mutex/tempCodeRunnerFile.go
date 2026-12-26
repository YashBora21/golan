package main

import (
	"fmt"
	"sync"
)

type post struct {
	views int
	mu    sync.Mutex
}

func (p *post) inc(wq *sync.WaitGroup) {
	defer func() {
		p.mu.Unlock()
		wq.Done()
	}()

	p.mu.Lock()
	p.views++
}

func main() {
	mypost := post{views: 0}
	var wq sync.WaitGroup

	for i := 0; i <= 100; i++ {
		wq.Add(1)
		go mypost.inc(&wq)
	}
	wq.Wait()
	fmt.Println(mypost.views)

}

/*
p.views++ looks like a single instruction, but the CPU breaks it into three separate steps:
1. Read the current value of p.views (e.g., 10).
2. Add 1 to it (10 + 1 = 11).
3. Write 11 back to p.views.
When two goroutines run at the exact same nanosecond:
• Goroutine A reads p.views (10).
• Goroutine B also reads p.views (10) before Goroutine A writes back.
• Goroutine A writes 11.
• Goroutine B also writes 11—overwriting Goroutine A's work. One view is lost forever.
*/
