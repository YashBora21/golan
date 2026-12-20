//it is an custom data structure use to make classes

package main

import (
	"fmt"
	"time"
)

// order struct

type order struct {
	id        string
	amt       float32
	status    string
	createdAT time.Time //nanosecond precision

}

// to connect with struct  we use reciver tyoe
func (o *order) changestatus(status string) {
	o.status = status

}

func main() {
	var order1 order = order{
		id:        "12",
		amt:       2000,
		status:    "recived",
		createdAT: time.Now(),
	}

	var order2 order = order{
		id:  "12",
		amt: 2000,
	}
	order2.createdAT = time.Now()
	order2.changestatus("Debarred")
	fmt.Println(order1, order2)
	fmt.Println(order2.status)
}
