package main

import "fmt"

type OrderStatus int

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
