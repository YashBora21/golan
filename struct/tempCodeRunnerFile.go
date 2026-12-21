//it is an custom data structure use to make classes

package main

import (
	"fmt"
	"time"
)

// customer (it is use as struct embeddings use for inheritance )
type customer struct {
	name  string
	phone string
}

// order struct

type order struct {
	id        string
	amt       float32
	status    string
	createdAT time.Time //nanosecond precision
	customer
}

// hack to use constructor
func NewOrder(id string, amt float32, status string) *order {
	return &order{
		id:     id,
		amt:    amt,
		status: status,
	}

}

// to connect with struct  we use reciver tyoe
func (o *order) changestatus(status string) {
	o.status = status

}

func main() {
	langauge := struct {
		name   string
		isgood bool
	}{"golang", true}
	fmt.Println(langauge)
	var order1 order = order{
		id:        "12",
		amt:       2000,
		status:    "recived",
		createdAT: time.Now(),
	}

	var order2 order = order{
		id:  "12",
		amt: 2000,
		customer: customer{
			name: "Yash",
		},
	}
	order2.createdAT = time.Now()
	order2.changestatus("Debarred")
	order2.phone = "8624962231"

	order3 := NewOrder("124", 12221, "notrecived")
	fmt.Println(order1, order2, order3)
	fmt.Println(order2.status)
}
