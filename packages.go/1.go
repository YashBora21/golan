package main

import (
	"fmt"

	"github.com/Yashbora21/golanggg/packages.go/auth"
)

func main() {
	auth.Login("Yash", "Yash123")
	session := auth.Getsession()
	fmt.Print(session)
}
