// important topic
package main

import "fmt"

//integrate payment gateway
/*# Go Interfaces: Simple Explanation

In Go, an **interface** is a contract that defines **behavior** (what a type *can do*), not **data** (what a type *is*).

Instead of listing struct names inside an interface, you list **method signatures**. Any struct that defines those exact methods automatically satisfies the interface—no `implements` keyword needed.

---

## Core Rules
1. **Define behavior, not types:** List method names, parameter types, and return types inside `type Name interface { ... }`.
2. **Implicit implementation:** If a struct has all the methods listed in the interface, Go automatically treats it as that interface type.
3. **Swap implementations easily:** Your main logic talks to the interface, allowing you to swap concrete structs (like `stripe` or `razorpay`) without changing your core code.
*/
type paymenter interface {
	payamount(name string, pay float32) // each inteface it is using it shold be use this method

}
type payment struct {
	gateway paymenter
}

func (p payment) makepayment(name string, amount float32) {
	p.gateway.payamount(name, amount)

}

type razorpay struct {
}
type stripe struct {
}

func (s stripe) payamount(name string, pay float32) {
	fmt.Printf("%s making paymnt of amount %.2f\n", name, pay)
}

func (r razorpay) payamount(name string, pay float32) {
	fmt.Printf("%s making paymnt of amount %.2f\n", name, pay)
}

func main() {
	payment1 := payment{gateway: stripe{}}
	payment1.makepayment("stripe", 1000)
	payment2 := payment{gateway: razorpay{}}
	payment2.makepayment("razorpay", 1000)
}

/*## Quick Analogy
Think of an interface like a **wall power socket**:
* **The Interface:** The socket shape and voltage rules.
* **The Structs:** A phone charger, laptop charger, or lamp.
* **How it works:** As long as the plug matches the socket's shape (implements the method), the wall provides power without caring what device is plugged in.*/
