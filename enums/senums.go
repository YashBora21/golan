package main

import "fmt"

type OrderStatus int

/*An enum (enumerated type) is a custom data type that restricts a variable to a predefined set of named constant values, preventing typos and invalid states.

Key Characteristics

• Fixed set of choices: Represents a closed list of options (such as order statuses: Received, Confirmed, Delivered, or days of the week).
• Type safety: Stops random strings or arbitrary numbers from being passed where only specific options are valid.
• How Go handles it: Go has no dedicated enum keyword; instead, you create a custom type (like type OrderStatus int or string) paired with a const block and iota.
*/
const (
	Unknown   OrderStatus = iota // 0
	Received                     // 1
	Confirmed                    // 2
	Delivered                    // 3
)

func (s OrderStatus) String() string {
	switch s {
	case Received:
		return "Received"
	case Confirmed:
		return "Confirmed"
	case Delivered:
		return "Delivered"
	default:
		return "Unknown"
	}
}

func changeOrder(status OrderStatus) {
	fmt.Println("Changing order status to:", status)
}

func main() {
	changeOrder(Received)  // Output: Changing order status to: Received
	changeOrder(Delivered) // Output: Changing order status to: Delivered
}
